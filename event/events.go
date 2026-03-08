package event

// 事件名称常量
const (
	EventArticleCreated        = "article:created"
	EventArticleDeleted        = "article:deleted"
	EventArticleMoved          = "article:moved"
	EventArticleContentUpdated = "article:content:updated"
)

// ArticleCreatedEvent 文章创建事件
type ArticleCreatedEvent struct {
	ArticleID uint
	FolderID  *uint
}

// Name 返回事件名称
func (e *ArticleCreatedEvent) Name() string {
	return EventArticleCreated
}

// ArticleDeletedEvent 文章删除事件
type ArticleDeletedEvent struct {
	ArticleID uint
	FolderID  *uint // 删除前所属的文件夹
}

// Name 返回事件名称
func (e *ArticleDeletedEvent) Name() string {
	return EventArticleDeleted
}

// ArticleMovedEvent 文章移动事件
type ArticleMovedEvent struct {
	ArticleID   uint
	OldFolderID *uint
	NewFolderID *uint
}

// Name 返回事件名称
func (e *ArticleMovedEvent) Name() string {
	return EventArticleMoved
}

// ArticleContentUpdatedEvent 文章内容更新事件
type ArticleContentUpdatedEvent struct {
	ArticleID   uint
	ContentType string // markdown, rich_text, table
}

// Name 返回事件名称
func (e *ArticleContentUpdatedEvent) Name() string {
	return EventArticleContentUpdated
}

// NewArticleCreatedEvent 创建文章创建事件
func NewArticleCreatedEvent(articleID uint, folderID *uint) *ArticleCreatedEvent {
	return &ArticleCreatedEvent{
		ArticleID: articleID,
		FolderID:  folderID,
	}
}

// NewArticleDeletedEvent 创建文章删除事件
func NewArticleDeletedEvent(articleID uint, folderID *uint) *ArticleDeletedEvent {
	return &ArticleDeletedEvent{
		ArticleID: articleID,
		FolderID:  folderID,
	}
}

// NewArticleMovedEvent 创建文章移动事件
func NewArticleMovedEvent(articleID uint, oldFolderID, newFolderID *uint) *ArticleMovedEvent {
	return &ArticleMovedEvent{
		ArticleID:   articleID,
		OldFolderID: oldFolderID,
		NewFolderID: newFolderID,
	}
}

// NewArticleContentUpdatedEvent 创建文章内容更新事件
func NewArticleContentUpdatedEvent(articleID uint, contentType string) *ArticleContentUpdatedEvent {
	return &ArticleContentUpdatedEvent{
		ArticleID:   articleID,
		ContentType: contentType,
	}
}
