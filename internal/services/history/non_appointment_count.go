package history

import (
	"context"
	"strings"

	"hello/internal/dao"
)

// CountNonAppointmentHistory 宝宝非预约历史条数（跨事件合计）。供 cash 开通门槛，禁止 cash 直查本库。
func CountNonAppointmentHistory(ctx context.Context, deviceNo string) (int, error) {
	deviceNo = strings.TrimSpace(deviceNo)
	if deviceNo == "" {
		return 0, nil
	}
	events, err := ListEventOptions(ctx)
	if err != nil {
		return 0, err
	}
	appt := make([]int64, 0)
	for _, ev := range events {
		if ev.IsAppointment == 1 && ev.Id > 0 {
			appt = append(appt, ev.Id)
		}
	}
	m := dao.History.Ctx(ctx).Where(dao.History.Columns().DeviceNo, deviceNo)
	if len(appt) > 0 {
		m = m.WhereNotIn(dao.History.Columns().EventId, appt)
	}
	n, err := m.Count()
	if err != nil {
		return 0, err
	}
	return n, nil
}

func historyEventIsAppointment(ctx context.Context, eventID int64) bool {
	if eventID <= 0 {
		return false
	}
	events, err := ListEventOptions(ctx)
	if err != nil {
		return false
	}
	for _, ev := range events {
		if ev.Id == eventID {
			return ev.IsAppointment == 1
		}
	}
	return false
}
