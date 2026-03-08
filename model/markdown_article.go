package model

import "time"

// MarkdownArticle Markdown文章实体
type MarkdownArticle struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	ArticleID     uint      `gorm:"uniqueIndex;not null" json:"article_id"`
	Content       string    `gorm:"type:text;not null" json:"content"`          // Markdown内容
	HTMLContent   string    `gorm:"type:longtext" json:"html_content"`          // 渲染后的HTML（缓存）
	FormatVersion string    `gorm:"size:20;default:'1.0'" json:"format_version"`
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null" json:"updated_at"`
}

// TableName 指定表名
func (MarkdownArticle) TableName() string {
	return "markdown_articles"
}
