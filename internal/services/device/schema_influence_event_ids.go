package device

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

// EnsureEventInfluenceEventIdsColumn 启动时保证 event.influence_event_ids 列存在（幂等）。
// 业务：影响本事件的事件名单，JSON 数组文本，默认 []。
func EnsureEventInfluenceEventIdsColumn(ctx context.Context) error {
	n, err := g.DB().GetValue(ctx, `
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'event' AND COLUMN_NAME = 'influence_event_ids'`)
	if err != nil {
		return err
	}
	if n.Int() > 0 {
		return nil
	}
	_, err = g.DB().Exec(ctx, `
ALTER TABLE event ADD COLUMN influence_event_ids TEXT NULL COMMENT '影响本事件的事件 id JSON 数组' AFTER merge_predict`)
	if err != nil {
		return err
	}
	_, err = g.DB().Exec(ctx, `UPDATE event SET influence_event_ids = '[]' WHERE influence_event_ids IS NULL OR influence_event_ids = ''`)
	if err != nil {
		return err
	}
	glog.Infof(ctx, "[device-schema] event.influence_event_ids 列已添加")
	return nil
}
