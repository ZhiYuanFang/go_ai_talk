// 按宝宝列出对应 wx 与账号：成员关系 ∪ 焦点漏网行。供 Hub 总览，不改扇出焦点列表。
package device

import (
	"context"
	"strings"

	"hello/internal/dao"

	"github.com/gogf/gf/v2/frame/g"
)

const listBabyWxAccountsMax = 64

// BabyWxAccountItem 宝宝对应账号展示行。
type BabyWxAccountItem struct {
	WxId    int64  `json:"wxId"`
	Account string `json:"account"`
}

// mergeBabyWxIDs 成员边在前、焦点漏网补后，去重保序。
func mergeBabyWxIDs(memberIDs, focusIDs []int64) []int64 {
	seen := make(map[int64]struct{}, len(memberIDs)+len(focusIDs))
	out := make([]int64, 0, len(memberIDs)+len(focusIDs))
	for _, id := range memberIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	for _, id := range focusIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func truncateBabyWxIDs(ids []int64, max int) (out []int64, truncated bool) {
	if max <= 0 {
		return []int64{}, len(ids) > 0
	}
	if len(ids) > max {
		return ids[:max], true
	}
	if ids == nil {
		return []int64{}, false
	}
	return ids, false
}

// ListBabyWxAccountsByDeviceNo 按成员关系 ∪ 焦点 device_no 列出 wxId+account。
// Args: deviceNo 宝宝设备号。
// Returns: 账号行、是否截断、错误。无对应账号返回空列表。
func ListBabyWxAccountsByDeviceNo(ctx context.Context, deviceNo string) (items []BabyWxAccountItem, truncated bool, err error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return []BabyWxAccountItem{}, false, nil
	}
	memberRows, err := g.DB().Model("wx_baby_member").Ctx(ctx).
		Fields("wx_id").Where("device_no", deviceNo).OrderAsc("id").All()
	if err != nil {
		return nil, false, err
	}
	memberIDs := make([]int64, 0, len(memberRows))
	for _, row := range memberRows {
		memberIDs = append(memberIDs, row["wx_id"].Int64())
	}
	cols := dao.Wx.Columns()
	focusRows, err := dao.Wx.Ctx(ctx).Fields(cols.Id, cols.Account).Where(cols.DeviceNo, deviceNo).All()
	if err != nil {
		return nil, false, err
	}
	accountByID := make(map[int64]string, len(focusRows))
	focusIDs := make([]int64, 0, len(focusRows))
	for _, row := range focusRows {
		id := row[cols.Id].Int64()
		focusIDs = append(focusIDs, id)
		accountByID[id] = strings.TrimSpace(row[cols.Account].String())
	}
	ids, truncated := truncateBabyWxIDs(mergeBabyWxIDs(memberIDs, focusIDs), listBabyWxAccountsMax)
	if truncated {
		g.Log().Warningf(ctx, "[device] ListBabyWxAccountsByDeviceNo truncated deviceNoLen=%d max=%d", len(deviceNo), listBabyWxAccountsMax)
	}
	missing := make([]int64, 0)
	for _, id := range ids {
		if _, ok := accountByID[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		accRows, accErr := dao.Wx.Ctx(ctx).Fields(cols.Id, cols.Account).WhereIn(cols.Id, missing).All()
		if accErr != nil {
			return nil, false, accErr
		}
		for _, row := range accRows {
			accountByID[row[cols.Id].Int64()] = strings.TrimSpace(row[cols.Account].String())
		}
	}
	items = make([]BabyWxAccountItem, 0, len(ids))
	for _, id := range ids {
		items = append(items, BabyWxAccountItem{WxId: id, Account: accountByID[id]})
	}
	return items, truncated, nil
}
