package history

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

// EnsureHistoryProExpectColumns 启动时保证 history Pro 预计列存在（幂等）。
// 与基础 expect_* 分列；缺列时 list 查询会失败，因此必须在监听前补齐。
func EnsureHistoryProExpectColumns(ctx context.Context) error {
	cols := []struct {
		name string
		ddl  string
	}{
		{"pro_expect_start_time", "ALTER TABLE history ADD COLUMN pro_expect_start_time BIGINT NULL COMMENT 'Pro 预计开始时间 unix 秒' AFTER expect_amount"},
		{"pro_expect_end_time", "ALTER TABLE history ADD COLUMN pro_expect_end_time BIGINT NULL COMMENT 'Pro 预计结束时间 unix 秒' AFTER pro_expect_start_time"},
		{"pro_expect_amount", "ALTER TABLE history ADD COLUMN pro_expect_amount DOUBLE NULL COMMENT 'Pro 预计数量（浮点）' AFTER pro_expect_end_time"},
	}
	for _, col := range cols {
		n, err := g.DB().GetValue(ctx, `
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'history' AND COLUMN_NAME = ?`, col.name)
		if err != nil {
			return err
		}
		if n.Int() > 0 {
			continue
		}
		if _, err = g.DB().Exec(ctx, col.ddl); err != nil {
			return fmt.Errorf("add history.%s: %w", col.name, err)
		}
		glog.Infof(ctx, "[history-schema] history.%s 列已添加", col.name)
	}
	return nil
}
