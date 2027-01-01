package devicectrl

import (
	"context"
	"errors"
	"net/http"
	"strings"

	device "hello/internal/services/device"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// deviceAdminEventAdd 管理端新增事件（multipart：name/eventType/extraNames/color/isAppointment/mergePredict，可选 logo）。
func AdminEventAdd(r *ghttp.Request, c *AdminCtrl) {
	if r.Method != http.MethodPost {
		r.Response.WriteStatusExit(http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	if err := c.requireAdmin(ctx); err != nil {
		writeDeviceAdminError(r, err)
		return
	}
	maxBytes := device.EventImageMaxBytes(ctx) + (4 << 20)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, "multipart 解析失败")
		return
	}
	name, eventType, extraNames, color, unit, isAppointment, mergePredict, err := parseEventMultipartFields(r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	influenceIDs, influenceSubmitted, err := parseEventInfluenceEventIDs(r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	if !influenceSubmitted {
		influenceIDs = []int64{}
	}
	parentID := r.GetForm("parentId").Int64()
	if parentID < 0 {
		parentID = 0
	}
	eventID, err := c.Admin.AddEvent(ctx, name, eventType, extraNames, color, unit, "", parentID, isAppointment, mergePredict, influenceIDs)
	if err != nil {
		writeDeviceAdminEventErr(r, err)
		return
	}
	logoPath, err := saveEventLogoFromRequest(ctx, r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	if logoPath != "" {
		if err := c.Admin.UpdateEvent(ctx, eventID, name, eventType, extraNames, color, unit, logoPath, nil, isAppointment, mergePredict, &influenceIDs); err != nil {
			writeDeviceAdminEventErr(r, err)
			return
		}
	}
	writeDeviceAdminOK(r, nil)
}

// deviceAdminEventUpdate 管理端更新事件（multipart，未传 logo 文件则保留原 logo）。
func AdminEventUpdate(r *ghttp.Request, c *AdminCtrl) {
	if r.Method != http.MethodPost {
		r.Response.WriteStatusExit(http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	if err := c.requireAdmin(ctx); err != nil {
		writeDeviceAdminError(r, err)
		return
	}
	maxBytes := device.EventImageMaxBytes(ctx) + (4 << 20)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, "multipart 解析失败")
		return
	}
	id := r.GetForm("id").Int64()
	if id <= 0 {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, "事件ID无效")
		return
	}
	name, eventType, extraNames, color, unit, isAppointment, mergePredict, err := parseEventMultipartFields(r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	influenceIDs, influenceSubmitted, err := parseEventInfluenceEventIDs(r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	var influencePtr *[]int64
	if influenceSubmitted {
		influencePtr = &influenceIDs
	}
	logoPath, err := saveEventLogoFromRequest(ctx, r)
	if err != nil {
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		return
	}
	var parentPtr *int64
	if parentID, ok := eventParentIDFromMultipart(r); ok {
		parentPtr = &parentID
	}
	if err := c.Admin.UpdateEvent(ctx, id, name, eventType, extraNames, color, unit, logoPath, parentPtr, isAppointment, mergePredict, influencePtr); err != nil {
		writeDeviceAdminEventErr(r, err)
		return
	}
	writeDeviceAdminOK(r, nil)
}

// eventParentIDFromMultipart 解析表单 parentId；第二返回值表示客户端是否显式提交该字段。
func eventParentIDFromMultipart(r *ghttp.Request) (int64, bool) {
	if r.Request.MultipartForm == nil {
		return 0, false
	}
	if _, ok := r.Request.MultipartForm.Value["parentId"]; !ok {
		return 0, false
	}
	return device.NormalizeEventParentIDForAPI(r.GetForm("parentId").Int64()), true
}

func parseEventMultipartFields(r *ghttp.Request) (name string, eventType string, extraNames, color, unit string, isAppointment, mergePredict int, err error) {
	name = strings.TrimSpace(r.GetForm("name").String())
	if name == "" {
		return "", "", "", "", "", 0, 0, gerror.New("事件名称不能为空")
	}
	eventType = device.NormalizeEventType(r.GetForm("eventType").String())
	if err := device.ValidateEventType(eventType); err != nil {
		return "", "", "", "", "", 0, 0, err
	}
	extraNames = r.GetForm("extraNames").String()
	color = strings.TrimSpace(r.GetForm("color").String())
	if err := device.ValidateEventColor(color); err != nil {
		return "", "", "", "", "", 0, 0, err
	}
	unit = strings.TrimSpace(r.GetForm("unit").String())
	isAppointment = parseBoolFormFlag(r.GetForm("isAppointment").String())
	mergePredict = parseBoolFormFlag(r.GetForm("mergePredict").String())
	return name, eventType, extraNames, color, unit, isAppointment, mergePredict, nil
}

// parseEventInfluenceEventIDs 解析表单 influenceEventIds。未提交该字段时 submitted=false。
func parseEventInfluenceEventIDs(r *ghttp.Request) (ids []int64, submitted bool, err error) {
	if r.Request.MultipartForm == nil {
		return nil, false, nil
	}
	vals, ok := r.Request.MultipartForm.Value["influenceEventIds"]
	if !ok {
		return nil, false, nil
	}
	raw := ""
	if len(vals) > 0 {
		raw = vals[0]
	}
	ids, err = device.ParseInfluenceEventIDsForm(raw)
	if err != nil {
		return nil, true, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return ids, true, nil
}

// parseBoolFormFlag 解析表单 0/1 类标志；1/true/on/yes 为 1，其余为 0。
func parseBoolFormFlag(raw string) int {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "on", "yes":
		return 1
	default:
		return 0
	}
}

func saveEventLogoFromRequest(ctx context.Context, r *ghttp.Request) (string, error) {
	file, hdr, err := r.Request.FormFile("logo")
	if err != nil {
		return "", nil
	}
	defer func() { _ = file.Close() }()
	return device.UploadEventLogo(ctx, hdr.Filename, file, hdr.Size)
}

func writeDeviceAdminOK(r *ghttp.Request, data interface{}) {
	r.Response.WriteJson(g.Map{"code": 0, "message": "OK", "data": data})
}

func writeDeviceAdminFail(r *ghttp.Request, code gcode.Code, msg string) {
	r.Response.WriteJson(g.Map{"code": code.Code(), "message": msg})
}

func writeDeviceAdminError(r *ghttp.Request, err error) {
	if e, ok := err.(*gerror.Error); ok {
		writeDeviceAdminFail(r, e.Code(), e.Error())
		return
	}
	writeDeviceAdminFail(r, gcode.CodeInternalError, err.Error())
}

func writeDeviceAdminEventErr(r *ghttp.Request, err error) {
	switch {
	case errors.Is(err, device.ErrEventExists):
		writeDeviceAdminFail(r, gcode.CodeInvalidOperation, err.Error())
	case errors.Is(err, device.ErrEventNotFound):
		writeDeviceAdminFail(r, gcode.CodeNotFound, err.Error())
	case errors.Is(err, device.ErrEventHasChildren):
		writeDeviceAdminFail(r, gcode.CodeInvalidOperation, err.Error())
	case errors.Is(err, device.ErrEventParentInvalid):
		writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
	case errors.Is(err, device.ErrEventParentCycle):
		writeDeviceAdminFail(r, gcode.CodeInvalidOperation, err.Error())
	default:
		if strings.TrimSpace(err.Error()) != "" {
			writeDeviceAdminFail(r, gcode.CodeInvalidParameter, err.Error())
		} else {
			writeDeviceAdminError(r, err)
		}
	}
}
