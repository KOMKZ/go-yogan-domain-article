package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// TableArticle 表格文章实体
type TableArticle struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	ArticleID   uint      `gorm:"uniqueIndex;not null" json:"article_id"`
	TableID     string    `gorm:"size:100;uniqueIndex;not null" json:"table_id"` // 前端tableId
	Structure   JSONArray `gorm:"type:json;not null" json:"structure"`           // 表结构定义
	ColumnOrder JSONArray `gorm:"type:json" json:"column_order"`                 // 列顺序
	Filters     JSONArray `gorm:"type:json" json:"filters"`                      // 过滤条件
	Version     int       `gorm:"not null;default:1" json:"version"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"not null" json:"updated_at"`
}

// TableName 指定表名
func (TableArticle) TableName() string {
	return "table_articles"
}

// TableArticleRow 表格文章行数据
type TableArticleRow struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	ArticleID uint      `gorm:"index;not null" json:"article_id"`
	RowData   JSONMap   `gorm:"type:json;not null" json:"row_data"`
	RowIndex  *int      `gorm:"index" json:"row_index"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
}

// TableName 指定表名
func (TableArticleRow) TableName() string {
	return "table_article_rows"
}

// JSONArray JSON数组类型
type JSONArray []map[string]interface{}

// Scan 实现 sql.Scanner 接口
func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// Value 实现 driver.Valuer 接口
func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// JSONMap JSON对象类型
type JSONMap map[string]interface{}

// Scan 实现 sql.Scanner 接口
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// Value 实现 driver.Valuer 接口
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}
