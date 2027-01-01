// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EventDao is the data access object for table event.
type EventDao struct {
	table   string       // table is the underlying table name of the DAO.
	group   string       // group is the database configuration group name of current DAO.
	columns EventColumns // columns contains all the column names of Table for convenient usage.
}

// EventColumns defines and stores column names for table event.
type EventColumns struct {
	Id            string //
	Name          string // 吃奶/睡觉/尿/屎等
	EventType     string // 事件类型，number: 计数，time:计时，one:一次性
	Unit          string // 计数单位，如 ml、次
	ExtraNames    string // name的其它表达方式
	Color         string //
	Logo          string //
	ParentId      string // 父类ID
	IsAppointment     string // 1=预约事件（不按作息间隔预测）
	MergePredict      string // 1=合并预测（仅有子根；供 Flutter）
	InfluenceEventIds string // 影响本事件的事件 id JSON 数组
}

// eventColumns holds the columns for table event.
var eventColumns = EventColumns{
	Id:            "id",
	Name:          "name",
	EventType:     "event_type",
	Unit:          "unit",
	ExtraNames:    "extra_names",
	Color:         "color",
	Logo:          "logo",
	ParentId:      "parent_id",
	IsAppointment:     "is_appointment",
	MergePredict:      "merge_predict",
	InfluenceEventIds: "influence_event_ids",
}

// NewEventDao creates and returns a new DAO object for table data access.
func NewEventDao() *EventDao {
	return &EventDao{
		group:   "default",
		table:   "event",
		columns: eventColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EventDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EventDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EventDao) Columns() EventColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EventDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EventDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EventDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
