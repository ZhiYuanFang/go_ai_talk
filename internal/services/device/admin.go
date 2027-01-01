package device

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"hello/internal/dao"
	"hello/internal/model/entity"
	"hello/internal/services/contracts"
	sharedtypes "hello/internal/shared/types"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

const fixedDeviceAdminPassword = "a521521521"

var (
	ErrDeviceExists        = errors.New("设备号已存在")
	ErrDeviceNotRegistered = errors.New("设备未注册，请先注册设备号")
	ErrEventExists         = errors.New("事件已存在")
	ErrEventNotFound       = errors.New("事件不存在")
	ErrEventHasChildren    = errors.New("该事件存在子事件，请先删除子事件")
	ErrEventParentInvalid  = errors.New("父事件不存在")
	ErrEventParentCycle    = errors.New("不能将父事件设为自己或其子事件")
	ErrActionNotFound      = errors.New("动作不存在")
)

type service struct{}

var insAdmin = &service{}

// DeviceAdmin 返回设备管理领域服务实现。
func DeviceAdmin() *service { return insAdmin }

func deviceAdminPasswordExpected() string {
	if v := strings.TrimSpace(os.Getenv("DEVICE_ADMIN_PASSWORD")); v != "" {
		return v
	}
	return fixedDeviceAdminPassword
}

func (s *service) VerifyPassword(password string) bool {
	expected := deviceAdminPasswordExpected()
	if expected == "" {
		return false
	}
	return strings.TrimSpace(password) == expected
}

func (s *service) Register(ctx context.Context, deviceNo string) (int64, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return 0, errors.New("deviceNo 不能为空")
	}
	count, err := dao.User.Ctx(ctx).Where(dao.User.Columns().DeviceNo, deviceNo).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, ErrDeviceExists
	}
	activeTime := time.Now().Unix()
	_, err = dao.User.Ctx(ctx).Data(g.Map{dao.User.Columns().DeviceNo: deviceNo, dao.User.Columns().ActiveTime: activeTime}).Insert()
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique") {
			return 0, ErrDeviceExists
		}
		return 0, err
	}
	return activeTime, nil
}

func (s *service) EnsureRegistered(ctx context.Context, deviceNo string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return errors.New("deviceNo 不能为空")
	}
	count, err := dao.User.Ctx(ctx).Where(dao.User.Columns().DeviceNo, deviceNo).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrDeviceNotRegistered
	}
	return nil
}

// SaveUserProfile 更新 user 表画像字段并同步刷新 Redis 画像缓存。
func (s *service) SaveUserProfile(ctx context.Context, deviceNo string, babyName string, birthdayUnixSec int64, sex int) error {
	deviceNo = strings.TrimSpace(deviceNo)
	babyName = strings.TrimSpace(babyName)
	if deviceNo == "" {
		return nil
	}
	if sex > 0 {
		sex = 1
	}
	_, err := dao.User.Ctx(ctx).Where(dao.User.Columns().DeviceNo, deviceNo).Data(g.Map{
		dao.User.Columns().BabyName: babyName,
		dao.User.Columns().Birthday: birthdayUnixSec,
		dao.User.Columns().Sex:      sex,
	}).Update()
	if err != nil {
		return err
	}
	_ = deviceCache.setUserProfile(ctx, cachedUserProfile{
		DeviceNo: deviceNo,
		BabyName: babyName,
		Birthday: birthdayUnixSec,
		Sex:      sex,
	})
	return nil
}

// InsertVoiceActionRecord 语音链路写入动作表，名称已存在时返回错误。
func (s *service) InsertVoiceActionRecord(ctx context.Context, name, targetType string) error {
	name = strings.TrimSpace(name)
	targetType = strings.TrimSpace(targetType)
	if name == "" {
		return errors.New("动作名称不能为空")
	}
	actions, err := s.ListActionsForAdmin(ctx)
	if err != nil {
		return err
	}
	for _, action := range actions {
		if strings.EqualFold(strings.TrimSpace(action.Name), name) {
			return errors.New("动作名称已存在")
		}
	}
	_, err = dao.Action.Ctx(ctx).Insert(&entity.Action{Name: name, TargetType: targetType})
	if err != nil {
		return err
	}
	if rows, listErr := s.ListActions(ctx); listErr == nil {
		_ = deviceCache.setActionOptions(ctx, rows)
	}
	return nil
}

// InsertOrGetEventByNeedle 统一意图路径下按名称插入事件并回读。
func (s *service) InsertOrGetEventByNeedle(ctx context.Context, needle string, eventType, unit string) (entity.Event, error) {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return entity.Event{}, errors.New("事件名为空")
	}
	created := entity.Event{
		Name:              needle,
		EventType:         NormalizeEventType(eventType),
		Unit:              strings.TrimSpace(unit),
		InfluenceEventIds: entity.InfluenceEventIDList{},
	}
	if _, insErr := dao.Event.Ctx(ctx).Insert(&created); insErr != nil {
		// 并发或重复名称可能导致唯一约束失败，后续回读仍可拿到已有行。
		_ = insErr
	}
	refreshEventOptionsCacheAfterMutate(ctx)
	var inserted entity.Event
	err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Name, needle).OrderDesc(dao.Event.Columns().Id).Limit(1).Scan(&inserted)
	return inserted, err
}

// ApplyDeepSeekEventExtractPersistence DeepSeek 抽取结果落库：合并 extra_names 或插入新事件。
func (s *service) ApplyDeepSeekEventExtractPersistence(ctx context.Context, out entity.Event) (entity.Event, string, error) {
	name := strings.TrimSpace(out.Name)
	if name == "" {
		return entity.Event{}, "", errors.New("未抽取到事件名称")
	}
	out.Name = name
	eventList, listErr := s.ListEvents(ctx)
	if listErr != nil {
		return entity.Event{}, "", listErr
	}
	oldEvent := entity.Event{}
	for _, e := range eventList {
		if strings.EqualFold(strings.TrimSpace(e.Name), name) {
			oldEvent = e
			break
		}
	}
	targetName := strings.TrimSpace(out.ExtraNames)
	if oldEvent.Id > 0 {
		if strings.TrimSpace(out.ExtraNames) == "" {
			return out, out.Name, errors.New("事件名称已存在")
		}
		extraNames := strings.Split(oldEvent.ExtraNames, ",")
		for _, extraName := range extraNames {
			if strings.TrimSpace(extraName) == strings.TrimSpace(out.ExtraNames) {
				return out, strings.TrimSpace(out.ExtraNames), errors.New("事件名称已存在")
			}
		}
		merged := strings.TrimSpace(out.ExtraNames)
		if strings.TrimSpace(oldEvent.ExtraNames) != "" {
			merged = strings.Join(extraNames, ",") + "," + merged
		}
		out.ExtraNames = merged
		_, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Name, name).Data(g.Map{
			dao.Event.Columns().ExtraNames: merged,
		}).Update()
		if err != nil {
			return entity.Event{}, "", err
		}
		refreshEventOptionsCacheAfterMutate(ctx)
		return out, targetName, nil
	}
	targetName = out.Name
	out.EventType = NormalizeEventType(out.EventType)
	if out.InfluenceEventIds == nil {
		out.InfluenceEventIds = entity.InfluenceEventIDList{}
	}
	if _, err := dao.Event.Ctx(ctx).Insert(&out); err != nil {
		return entity.Event{}, "", err
	}
	refreshEventOptionsCacheAfterMutate(ctx)
	return out, targetName, nil
}

func (s *service) UpdateLastTalk(ctx context.Context, deviceNo, ask, answer string) error {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return errors.New("deviceNo 不能为空")
	}
	if err := s.EnsureRegistered(ctx, deviceNo); err != nil {
		return err
	}
	_, err := dao.User.Ctx(ctx).Where(dao.User.Columns().DeviceNo, deviceNo).Data(g.Map{
		dao.User.Columns().LastTalkTime:   time.Now().Unix(),
		dao.User.Columns().LastTalkAsk:    strings.TrimSpace(ask),
		dao.User.Columns().LastTalkAnswer: strings.TrimSpace(answer),
	}).Update()
	return err
}

func (s *service) List(ctx context.Context) ([]entity.User, error) {
	return listUsersWithRetry(ctx)
}

func eventListFields() []interface{} {
	c := dao.Event.Columns()
	return []interface{}{
		c.Id, c.Name, c.EventType, c.Unit, c.ExtraNames, c.Logo, c.Color, c.ParentId, c.IsAppointment, c.MergePredict, c.InfluenceEventIds,
	}
}

// normalizeIsAppointment 将预约标志规范为 0/1。
func normalizeIsAppointment(v int) int {
	if v != 0 {
		return 1
	}
	return 0
}

// normalizeMergePredict 将合并预测标志规范为 0/1。
func normalizeMergePredict(v int) int {
	if v != 0 {
		return 1
	}
	return 0
}

// resolveMergePredictForWrite 仅「parent_id=0 且存在直接子」可保留 1；否则强制 0。
// eventID<=0 表示新增（尚无子），恒为 0。requested 为请求值；不满足条件时 WARN。
func resolveMergePredictForWrite(ctx context.Context, eventID, parentID int64, requested int) (int, error) {
	requested = normalizeMergePredict(requested)
	if requested == 0 {
		return 0, nil
	}
	parentID = normalizeEventParentID(parentID)
	if parentID != 0 || eventID <= 0 {
		glog.Warningf(ctx, "[event-merge-predict] force 0 reason=not_root_with_children eventId=%d parentId=%d", eventID, parentID)
		return 0, nil
	}
	n, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().ParentId, eventID).Count()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		glog.Warningf(ctx, "[event-merge-predict] force 0 reason=root_without_children eventId=%d", eventID)
		return 0, nil
	}
	return 1, nil
}

// NormalizeEventParentIDForAPI 将 parent_id 规范为非负；0 表示根节点（供 HTTP 层解析表单）。
func NormalizeEventParentIDForAPI(parentID int64) int64 {
	return normalizeEventParentID(parentID)
}

// normalizeEventParentID 将 parent_id 规范为非负；0 表示根节点。
func normalizeEventParentID(parentID int64) int64 {
	if parentID < 0 {
		return 0
	}
	return parentID
}

// eventNameExistsUnderParent 同父下 name 是否已被占用（excludeID>0 时排除自身，用于更新）。
func eventNameExistsUnderParent(ctx context.Context, parentID int64, name string, excludeID int64) (bool, error) {
	parentID = normalizeEventParentID(parentID)
	m := dao.Event.Ctx(ctx).
		Where(dao.Event.Columns().ParentId, parentID).
		Where(dao.Event.Columns().Name, strings.TrimSpace(name))
	if excludeID > 0 {
		m = m.Where(fmt.Sprintf("%s<>?", dao.Event.Columns().Id), excludeID)
	}
	n, err := m.Count()
	return n > 0, err
}

// eventDescendantIDs 返回 rootID 的全部后代事件 id（不含 rootID 自身）。
func eventDescendantIDs(ctx context.Context, rootID int64) (map[int64]struct{}, error) {
	out := make(map[int64]struct{})
	if rootID <= 0 {
		return out, nil
	}
	rows := make([]entity.Event, 0)
	if err := dao.Event.Ctx(ctx).Fields(dao.Event.Columns().Id, dao.Event.Columns().ParentId).Scan(&rows); err != nil {
		return nil, err
	}
	childrenByParent := make(map[int64][]int64)
	for _, row := range rows {
		pid := normalizeEventParentID(row.ParentId)
		childrenByParent[pid] = append(childrenByParent[pid], row.Id)
	}
	stack := append([]int64(nil), childrenByParent[rootID]...)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, seen := out[id]; seen {
			continue
		}
		out[id] = struct{}{}
		stack = append(stack, childrenByParent[id]...)
	}
	return out, nil
}

func validateEventParentChange(ctx context.Context, eventID, newParentID int64) error {
	newParentID = normalizeEventParentID(newParentID)
	if newParentID == 0 {
		return nil
	}
	if newParentID == eventID {
		return ErrEventParentCycle
	}
	n, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, newParentID).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrEventParentInvalid
	}
	desc, err := eventDescendantIDs(ctx, eventID)
	if err != nil {
		return err
	}
	if _, isDesc := desc[newParentID]; isDesc {
		return ErrEventParentCycle
	}
	return nil
}

func normalizeEventRows(rows []entity.Event) {
	for i := range rows {
		rows[i].Logo = NormalizeEventLogoStored(rows[i].Logo)
		if rows[i].InfluenceEventIds == nil {
			rows[i].InfluenceEventIds = entity.InfluenceEventIDList{}
		}
	}
}

// AddEvent 新增事件字典。
// mergePredict 入参保留与 Update 对称；新增时尚无子节点，写库恒为 0。
func (s *service) AddEvent(ctx context.Context, name string, eventType string, extraNames, color, unit, logoPath string, parentID int64, isAppointment, mergePredict int, influenceEventIds []int64) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("事件名称不能为空")
	}
	if err := ValidateEventColor(color); err != nil {
		return 0, err
	}
	if err := ValidateEventType(eventType); err != nil {
		return 0, err
	}
	eventType = NormalizeEventType(eventType)
	parentID = normalizeEventParentID(parentID)
	isAppointment = normalizeIsAppointment(isAppointment)
	// 新增行尚无直接子，合并预测不可开；resolve 用 eventID=0 强制 0。
	mergePredict, err := resolveMergePredictForWrite(ctx, 0, parentID, mergePredict)
	if err != nil {
		return 0, err
	}
	if parentID > 0 {
		parentCount, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, parentID).Count()
		if err != nil {
			return 0, err
		}
		if parentCount == 0 {
			return 0, ErrEventNotFound
		}
	}
	exists, err := eventNameExistsUnderParent(ctx, parentID, name, 0)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, ErrEventExists
	}
	logoPath = NormalizeEventLogoStored(logoPath)
	influence, err := resolveInfluenceEventIDsForWrite(ctx, 0, influenceEventIds)
	if err != nil {
		return 0, err
	}
	result, err := dao.Event.Ctx(ctx).Data(g.Map{
		dao.Event.Columns().Name:              name,
		dao.Event.Columns().EventType:         eventType,
		dao.Event.Columns().Unit:              strings.TrimSpace(unit),
		dao.Event.Columns().ExtraNames:        strings.TrimSpace(extraNames),
		dao.Event.Columns().Color:             strings.TrimSpace(color),
		dao.Event.Columns().Logo:              logoPath,
		dao.Event.Columns().ParentId:          parentID,
		dao.Event.Columns().IsAppointment:     isAppointment,
		dao.Event.Columns().MergePredict:      mergePredict,
		dao.Event.Columns().InfluenceEventIds: encodeInfluenceEventIDs(influence),
	}).Insert()
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique") {
			return 0, ErrEventExists
		}
		return 0, err
	}
	id, _ := result.LastInsertId()
	// 事件元数据有变更时，从 DB 重建缓存快照（勿经 ListEvents，避免写回旧缓存）。
	refreshEventOptionsCacheAfterMutate(ctx)
	return id, err
}

func (s *service) ListEvents(ctx context.Context) ([]entity.Event, error) {
	if rows, ok, err := deviceCache.getEventOptions(ctx); err == nil && ok {
		normalizeEventRows(rows)
		return rows, nil
	}
	rows := make([]entity.Event, 0)
	err := dao.Event.Ctx(ctx).Fields(eventListFields()...).OrderAsc(dao.Event.Columns().Id).Scan(&rows)
	if err == nil {
		normalizeEventRows(rows)
		_ = deviceCache.setEventOptions(ctx, rows)
	}
	return rows, err
}

// CountRootEvents 统计事件字典一级根数量（parent_id=0，含无子根如「洗澡」）。
// 业务：供 cash catalog 聚合 totalActivatableCount（预测可激活天花板）。
// Returns: 一级根个数；Side Effects: 无写库。
func (s *service) CountRootEvents(ctx context.Context) (int, error) {
	return dao.Event.Ctx(ctx).Where(dao.Event.Columns().ParentId, 0).Count()
}

// CountNonLeafEvents 历史方法名：语义已改为一级根计数，委托 CountRootEvents。
// 保留以免调用方符号中断；与 voice「非叶子须追问」无关。
func (s *service) CountNonLeafEvents(ctx context.Context) (int, error) {
	return s.CountRootEvents(ctx)
}

// UpdateEvent 更新事件字典；parentID 非 nil 时同时修改 parent_id（0 表示升为根）。
// isAppointment 为 0/1 预约标志；mergePredict 仅有子根可置 1，否则强制 0。
func (s *service) UpdateEvent(ctx context.Context, id int64, name string, eventType string, extraNames, color, unit, logoPath string, parentID *int64, isAppointment, mergePredict int, influenceEventIds *[]int64) error {
	if id <= 0 {
		return errors.New("事件ID无效")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("事件名称不能为空")
	}
	if err := ValidateEventColor(color); err != nil {
		return err
	}
	if err := ValidateEventType(eventType); err != nil {
		return err
	}
	eventType = NormalizeEventType(eventType)
	isAppointment = normalizeIsAppointment(isAppointment)
	idCount, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).Count()
	if err != nil {
		return err
	}
	if idCount == 0 {
		return ErrEventNotFound
	}
	var existing entity.Event
	if err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).
		Fields(dao.Event.Columns().ParentId).
		Scan(&existing); err != nil {
		return err
	}
	targetParent := normalizeEventParentID(existing.ParentId)
	if parentID != nil {
		targetParent = normalizeEventParentID(*parentID)
		if targetParent != normalizeEventParentID(existing.ParentId) {
			if err := validateEventParentChange(ctx, id, targetParent); err != nil {
				return err
			}
		}
	}
	mergePredict, err = resolveMergePredictForWrite(ctx, id, targetParent, mergePredict)
	if err != nil {
		return err
	}
	exists, err := eventNameExistsUnderParent(ctx, targetParent, name, id)
	if err != nil {
		return err
	}
	if exists {
		return ErrEventExists
	}
	data := g.Map{
		dao.Event.Columns().Name:          name,
		dao.Event.Columns().EventType:     eventType,
		dao.Event.Columns().Unit:          strings.TrimSpace(unit),
		dao.Event.Columns().ExtraNames:    strings.TrimSpace(extraNames),
		dao.Event.Columns().Color:         strings.TrimSpace(color),
		dao.Event.Columns().IsAppointment: isAppointment,
		dao.Event.Columns().MergePredict:  mergePredict,
	}
	if influenceEventIds != nil {
		influence, ferr := resolveInfluenceEventIDsForWrite(ctx, id, *influenceEventIds)
		if ferr != nil {
			return ferr
		}
		data[dao.Event.Columns().InfluenceEventIds] = encodeInfluenceEventIDs(influence)
	}
	if parentID != nil {
		data[dao.Event.Columns().ParentId] = targetParent
	}
	if lp := NormalizeEventLogoStored(logoPath); lp != "" {
		data[dao.Event.Columns().Logo] = lp
	}
	_, err = dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).Data(data).Update()
	if err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique") {
			return ErrEventExists
		}
	}
	if err == nil {
		refreshEventOptionsCacheAfterMutate(ctx)
	}
	return err
}

// DeleteEvent 删除叶子事件；若原父变为「无子根」则清零父的 merge_predict。
func (s *service) DeleteEvent(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("事件ID无效")
	}
	n, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrEventNotFound
	}
	childCount, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().ParentId, id).Count()
	if err != nil {
		return err
	}
	if childCount > 0 {
		return ErrEventHasChildren
	}
	// 删前记下父 id，供删后判断是否变为无子根。
	var existing entity.Event
	if err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).
		Fields(dao.Event.Columns().ParentId).
		Scan(&existing); err != nil {
		return err
	}
	parentOfDeleted := normalizeEventParentID(existing.ParentId)
	_, err = dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, id).Delete()
	if err != nil {
		return err
	}
	if parentOfDeleted > 0 {
		if clearErr := clearMergePredictIfChildlessRoot(ctx, parentOfDeleted); clearErr != nil {
			glog.Warningf(ctx, "[event-merge-predict] clear parent after delete failed parentId=%d err=%v", parentOfDeleted, clearErr)
		}
	}
	if stripErr := stripDeletedEventFromInfluenceLists(ctx, id); stripErr != nil {
		glog.Warningf(ctx, "[event-influence] strip deleted id=%d from lists failed err=%v", id, stripErr)
	}
	refreshEventOptionsCacheAfterMutate(ctx)
	return nil
}

// clearMergePredictIfChildlessRoot 若 eventID 为根且已无直接子，则强制 merge_predict=0。
func clearMergePredictIfChildlessRoot(ctx context.Context, eventID int64) error {
	if eventID <= 0 {
		return nil
	}
	// 可能无行（父已被删）：用 One+IsEmpty，禁止把空集当系统失败。
	record, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, eventID).
		Fields(dao.Event.Columns().Id, dao.Event.Columns().ParentId, dao.Event.Columns().MergePredict).
		One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return nil
	}
	var row entity.Event
	if err := record.Struct(&row); err != nil {
		return err
	}
	if normalizeEventParentID(row.ParentId) != 0 {
		return nil
	}
	remain, err := dao.Event.Ctx(ctx).Where(dao.Event.Columns().ParentId, eventID).Count()
	if err != nil {
		return err
	}
	if remain > 0 || normalizeMergePredict(row.MergePredict) == 0 {
		return nil
	}
	_, err = dao.Event.Ctx(ctx).Where(dao.Event.Columns().Id, eventID).Data(g.Map{
		dao.Event.Columns().MergePredict: 0,
	}).Update()
	if err == nil {
		glog.Infof(ctx, "[event-merge-predict] cleared merge_predict on childless root eventId=%d", eventID)
	}
	return err
}

func (s *service) ListQAPage(ctx context.Context, page, pageSize int) (contracts.QaPageResult, error) {
	// qa 表仅在 voice 库存在，device 进程经 HTTP 委派到 voice-service。
	return fetchQaPageFromVoiceHTTP(ctx, page, pageSize)
}

func (s *service) DeleteQA(ctx context.Context, id int64) error {
	return deleteQaFromVoiceHTTP(ctx, id)
}

func (s *service) ListActionsForAdmin(ctx context.Context) ([]sharedtypes.AdminActionItem, error) {
	actions, err := s.ListActions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]sharedtypes.AdminActionItem, 0, len(actions))
	for _, a := range actions {
		out = append(out, sharedtypes.AdminActionItem{
			Id:              a.Id,
			Name:            a.Name,
			TargetType:      a.TargetType,
			TargetTypeLabel: actionTargetTypeChinese(a.TargetType),
		})
	}
	return out, nil
}

// ListActions 返回动作列表（含缓存优先读）。
func (s *service) ListActions(ctx context.Context) ([]entity.Action, error) {
	if rows, ok, err := deviceCache.getActionOptions(ctx); err == nil && ok {
		return rows, nil
	}
	rows := make([]entity.Action, 0)
	err := dao.Action.Ctx(ctx).Fields(
		dao.Action.Columns().Id,
		dao.Action.Columns().Name,
		dao.Action.Columns().TargetType,
	).OrderAsc(dao.Action.Columns().Id).Scan(&rows)
	if err == nil {
		_ = deviceCache.setActionOptions(ctx, rows)
	}
	return rows, err
}

func (s *service) UpdateAction(ctx context.Context, id int64, name, targetType string) error {
	if id <= 0 {
		return errors.New("动作ID无效")
	}
	name = strings.TrimSpace(name)
	targetType = strings.TrimSpace(targetType)
	if name == "" {
		return errors.New("动作名称不能为空")
	}
	if targetType == "" {
		return errors.New("动作目标不能为空")
	}
	n, err := dao.Action.Ctx(ctx).Where(dao.Action.Columns().Id, id).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrActionNotFound
	}
	_, err = dao.Action.Ctx(ctx).Where(dao.Action.Columns().Id, id).Data(g.Map{
		dao.Action.Columns().Name:       name,
		dao.Action.Columns().TargetType: targetType,
	}).Update()
	if err == nil {
		if rows, listErr := s.ListActions(ctx); listErr == nil {
			_ = deviceCache.setActionOptions(ctx, rows)
		}
	}
	return err
}

func (s *service) DeleteAction(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("动作ID无效")
	}
	n, err := dao.Action.Ctx(ctx).Where(dao.Action.Columns().Id, id).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrActionNotFound
	}
	_, err = dao.Action.Ctx(ctx).Where(dao.Action.Columns().Id, id).Delete()
	if err == nil {
		if rows, listErr := s.ListActions(ctx); listErr == nil {
			_ = deviceCache.setActionOptions(ctx, rows)
		}
	}
	return err
}

func listUsersWithRetry(ctx context.Context) ([]entity.User, error) {
	const maxAttempts = 3
	backoff := 300 * time.Millisecond
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		rows := make([]entity.User, 0)
		err := dao.User.Ctx(ctx).Fields(
			dao.User.Columns().DeviceNo,
			dao.User.Columns().BabyName,
			dao.User.Columns().ActiveTime,
			dao.User.Columns().LastTalkTime,
			dao.User.Columns().LastTalkAsk,
			dao.User.Columns().LastTalkAnswer,
			dao.User.Columns().LastApiPath,
			dao.User.Columns().LastApiAt,
		).OrderAsc(dao.User.Columns().Id).Scan(&rows)
		if err == nil {
			return rows, nil
		}
		lastErr = err
		if !isRetryableDBErr(err) || attempt == maxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
	}
	return nil, lastErr
}

func isRetryableDBErr(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}
	msg := strings.ToLower(strings.TrimSpace(err.Error()))
	for _, s := range []string{"dial tcp", "connectex", "i/o timeout", "connection reset", "connection refused", "broken pipe"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

func actionTargetTypeChinese(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "start":
		return "开始"
	case "end":
		return "结束"
	case "one":
		return "单次"
	case "exit":
		return "退出"
	case "suggest":
		return "建议"
	case "search":
		return "查询"
	case "conversation":
		return "闲聊"
	default:
		return "未知"
	}
}
