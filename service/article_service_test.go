package service

import (
	"context"
	"testing"

	articleErrors "github.com/KOMKZ/go-yogan-domain-article/errors"
	"github.com/KOMKZ/go-yogan-domain-article/model"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

// MockArticleRepository mock 文章仓储
type MockArticleRepository struct {
	articles map[uint]*model.Article
	nextID   uint
}

func NewMockArticleRepository() *MockArticleRepository {
	return &MockArticleRepository{
		articles: make(map[uint]*model.Article),
		nextID:   1,
	}
}

func (m *MockArticleRepository) Create(ctx context.Context, article *model.Article) error {
	article.ID = m.nextID
	m.nextID++
	m.articles[article.ID] = article
	return nil
}

func (m *MockArticleRepository) Update(ctx context.Context, article *model.Article) error {
	m.articles[article.ID] = article
	return nil
}

func (m *MockArticleRepository) FindByID(ctx context.Context, id uint) (*model.Article, error) {
	if a, ok := m.articles[id]; ok {
		return a, nil
	}
	return nil, nil
}

func (m *MockArticleRepository) Delete(ctx context.Context, id uint) error {
	if a, ok := m.articles[id]; ok {
		a.Status = model.StatusDeleted
	}
	return nil
}

func (m *MockArticleRepository) Paginate(ctx context.Context, page, pageSize int, ownerId *uint, ownerType, articleType, title string, folderID *uint) ([]model.Article, int64, error) {
	var result []model.Article
	for _, a := range m.articles {
		if a.Status != model.StatusDeleted {
			result = append(result, *a)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockArticleRepository) PaginateByFolderIDs(ctx context.Context, page, pageSize int, ownerId *uint, ownerType, articleType, title string, folderIDs []uint) ([]model.Article, int64, error) {
	return m.Paginate(ctx, page, pageSize, ownerId, ownerType, articleType, title, nil)
}

func (m *MockArticleRepository) CountByFolderID(ctx context.Context, folderID uint) (int64, error) {
	var count int64
	for _, a := range m.articles {
		if a.FolderID != nil && *a.FolderID == folderID && a.Status != model.StatusDeleted {
			count++
		}
	}
	return count, nil
}

func (m *MockArticleRepository) FindByFolderID(ctx context.Context, folderID uint) ([]model.Article, error) {
	var result []model.Article
	for _, a := range m.articles {
		if a.FolderID != nil && *a.FolderID == folderID && a.Status != model.StatusDeleted {
			result = append(result, *a)
		}
	}
	return result, nil
}

// MockMarkdownRepository mock Markdown仓储
type MockMarkdownRepository struct {
	markdowns map[uint]*model.MarkdownArticle
	nextID    uint
}

func NewMockMarkdownRepository() *MockMarkdownRepository {
	return &MockMarkdownRepository{
		markdowns: make(map[uint]*model.MarkdownArticle),
		nextID:    1,
	}
}

func (m *MockMarkdownRepository) Create(ctx context.Context, article *model.MarkdownArticle) error {
	article.ID = m.nextID
	m.nextID++
	m.markdowns[article.ArticleID] = article
	return nil
}

func (m *MockMarkdownRepository) Update(ctx context.Context, article *model.MarkdownArticle) error {
	m.markdowns[article.ArticleID] = article
	return nil
}

func (m *MockMarkdownRepository) FindByArticleID(ctx context.Context, articleID uint) (*model.MarkdownArticle, error) {
	if md, ok := m.markdowns[articleID]; ok {
		return md, nil
	}
	return nil, nil
}

func (m *MockMarkdownRepository) DeleteByArticleID(ctx context.Context, articleID uint) error {
	delete(m.markdowns, articleID)
	return nil
}

// MockRichTextRepository mock 富文本仓储
type MockRichTextRepository struct {
	richTexts map[uint]*model.RichTextArticle
	nextID    uint
}

func NewMockRichTextRepository() *MockRichTextRepository {
	return &MockRichTextRepository{
		richTexts: make(map[uint]*model.RichTextArticle),
		nextID:    1,
	}
}

func (m *MockRichTextRepository) Create(ctx context.Context, article *model.RichTextArticle) error {
	article.ID = m.nextID
	m.nextID++
	m.richTexts[article.ArticleID] = article
	return nil
}

func (m *MockRichTextRepository) Update(ctx context.Context, article *model.RichTextArticle) error {
	m.richTexts[article.ArticleID] = article
	return nil
}

func (m *MockRichTextRepository) FindByArticleID(ctx context.Context, articleID uint) (*model.RichTextArticle, error) {
	if rt, ok := m.richTexts[articleID]; ok {
		return rt, nil
	}
	return nil, nil
}

func (m *MockRichTextRepository) DeleteByArticleID(ctx context.Context, articleID uint) error {
	delete(m.richTexts, articleID)
	return nil
}

// MockTableRepository mock 表格仓储
type MockTableRepository struct {
	tables map[uint]*model.TableArticle
	nextID uint
}

func NewMockTableRepository() *MockTableRepository {
	return &MockTableRepository{
		tables: make(map[uint]*model.TableArticle),
		nextID: 1,
	}
}

func (m *MockTableRepository) Create(ctx context.Context, article *model.TableArticle) error {
	article.ID = m.nextID
	m.nextID++
	m.tables[article.ArticleID] = article
	return nil
}

func (m *MockTableRepository) Update(ctx context.Context, article *model.TableArticle) error {
	m.tables[article.ArticleID] = article
	return nil
}

func (m *MockTableRepository) FindByArticleID(ctx context.Context, articleID uint) (*model.TableArticle, error) {
	if t, ok := m.tables[articleID]; ok {
		return t, nil
	}
	return nil, nil
}

func (m *MockTableRepository) FindByTableID(ctx context.Context, tableID string) (*model.TableArticle, error) {
	for _, t := range m.tables {
		if t.TableID == tableID {
			return t, nil
		}
	}
	return nil, nil
}

func (m *MockTableRepository) DeleteByArticleID(ctx context.Context, articleID uint) error {
	delete(m.tables, articleID)
	return nil
}

// MockTableRowRepository mock 表格行仓储
type MockTableRowRepository struct {
	rows   map[uint][]model.TableArticleRow
	nextID uint
}

func NewMockTableRowRepository() *MockTableRowRepository {
	return &MockTableRowRepository{
		rows:   make(map[uint][]model.TableArticleRow),
		nextID: 1,
	}
}

func (m *MockTableRowRepository) Create(ctx context.Context, row *model.TableArticleRow) error {
	row.ID = m.nextID
	m.nextID++
	m.rows[row.ArticleID] = append(m.rows[row.ArticleID], *row)
	return nil
}

func (m *MockTableRowRepository) BatchCreate(ctx context.Context, rows []model.TableArticleRow) error {
	for i := range rows {
		rows[i].ID = m.nextID
		m.nextID++
		m.rows[rows[i].ArticleID] = append(m.rows[rows[i].ArticleID], rows[i])
	}
	return nil
}

func (m *MockTableRowRepository) FindByArticleID(ctx context.Context, articleID uint) ([]model.TableArticleRow, error) {
	return m.rows[articleID], nil
}

func (m *MockTableRowRepository) DeleteByArticleID(ctx context.Context, articleID uint) error {
	delete(m.rows, articleID)
	return nil
}

func (m *MockTableRowRepository) ReplaceAll(ctx context.Context, articleID uint, rows []model.TableArticleRow) error {
	m.rows[articleID] = rows
	return nil
}

func createTestService() *ArticleService {
	return NewArticleService(
		NewMockArticleRepository(),
		NewMockMarkdownRepository(),
		NewMockRichTextRepository(),
		NewMockTableRepository(),
		NewMockTableRowRepository(),
		logger.GetLogger("article_test"),
	)
}

func TestArticleService_CreateMarkdownArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, err := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "测试Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	if err != nil {
		t.Fatalf("CreateMarkdownArticle failed: %v", err)
	}
	if article.Title != "测试Markdown" {
		t.Errorf("Expected title '测试Markdown', got '%s'", article.Title)
	}
	if article.ArticleType != model.ArticleTypeMarkdown {
		t.Errorf("Expected type 'markdown', got '%s'", article.ArticleType)
	}
}

func TestArticleService_GetArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	created, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	found, err := svc.GetArticle(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetArticle failed: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("Expected ID %d, got %d", created.ID, found.ID)
	}
}

func TestArticleService_GetArticle_NotFound(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	_, err := svc.GetArticle(ctx, 9999)
	if err != articleErrors.ErrArticleNotFound {
		t.Errorf("Expected ErrArticleNotFound, got %v", err)
	}
}

func TestArticleService_DeleteArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "待删除",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	err := svc.DeleteArticle(ctx, article.ID)
	if err != nil {
		t.Fatalf("DeleteArticle failed: %v", err)
	}

	_, err = svc.GetArticle(ctx, article.ID)
	if err != articleErrors.ErrArticleDeleted {
		t.Errorf("Expected ErrArticleDeleted after delete, got %v", err)
	}
}

func TestArticleService_CreateRichTextArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, err := svc.CreateRichTextArticle(ctx, &CreateRichTextArticleInput{
		Title:     "富文本测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "<p>Hello</p>",
	})

	if err != nil {
		t.Fatalf("CreateRichTextArticle failed: %v", err)
	}
	if article.ArticleType != model.ArticleTypeRichText {
		t.Errorf("Expected type 'rich_text', got '%s'", article.ArticleType)
	}
}

func TestArticleService_CreateTableArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, err := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "表格测试",
		TableID:   "test-table-001",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{
			{"field": "name", "type": "string"},
		},
		Data: []map[string]interface{}{
			{"name": "row1"},
		},
	})

	if err != nil {
		t.Fatalf("CreateTableArticle failed: %v", err)
	}
	if article.ArticleType != model.ArticleTypeTable {
		t.Errorf("Expected type 'table', got '%s'", article.ArticleType)
	}
}

func TestArticleService_MoveToFolder(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "移动测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	folderID := uint(100)
	err := svc.MoveToFolder(ctx, article.ID, &folderID)
	if err != nil {
		t.Fatalf("MoveToFolder failed: %v", err)
	}

	updated, _ := svc.GetArticle(ctx, article.ID)
	if updated.FolderID == nil || *updated.FolderID != folderID {
		t.Errorf("Expected FolderID %d, got %v", folderID, updated.FolderID)
	}
}

func TestArticleService_InvalidArticleType(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	_, err := svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "测试",
		ArticleType: "invalid_type",
		OwnerID:     1,
		OwnerType:   "admin",
	})

	if err != articleErrors.ErrInvalidArticleType {
		t.Errorf("Expected ErrInvalidArticleType, got %v", err)
	}
}

func TestArticleService_UpdateArticle(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "原标题",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	newTitle := "新标题"
	err := svc.UpdateArticle(ctx, article.ID, &UpdateArticleInput{
		Title: &newTitle,
	})
	if err != nil {
		t.Fatalf("UpdateArticle failed: %v", err)
	}

	updated, _ := svc.GetArticle(ctx, article.ID)
	if updated.Title != "新标题" {
		t.Errorf("Expected title '新标题', got '%s'", updated.Title)
	}
}

func TestArticleService_UpdateArticle_NotFound(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	newTitle := "新标题"
	err := svc.UpdateArticle(ctx, 9999, &UpdateArticleInput{
		Title: &newTitle,
	})
	if err != articleErrors.ErrArticleNotFound {
		t.Errorf("Expected ErrArticleNotFound, got %v", err)
	}
}

func TestArticleService_UpdateArticle_WithStatus(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	newStatus := model.StatusDraft
	err := svc.UpdateArticle(ctx, article.ID, &UpdateArticleInput{
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("UpdateArticle failed: %v", err)
	}

	updated, _ := svc.GetArticle(ctx, article.ID)
	if updated.Status != model.StatusDraft {
		t.Errorf("Expected status %d (draft), got %d", model.StatusDraft, updated.Status)
	}
}

func TestArticleService_UpdateArticle_WithFolderID(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content",
	})

	newFolderID := uint(100)
	pFolderID := &newFolderID
	err := svc.UpdateArticle(ctx, article.ID, &UpdateArticleInput{
		FolderID: &pFolderID,
	})
	if err != nil {
		t.Fatalf("UpdateArticle failed: %v", err)
	}

	updated, _ := svc.GetArticle(ctx, article.ID)
	if updated.FolderID == nil || *updated.FolderID != 100 {
		t.Errorf("Expected FolderID 100, got %v", updated.FolderID)
	}
}

func TestArticleService_ListArticles(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	_, _ = svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "文章1",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content1",
	})
	_, _ = svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "文章2",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "content2",
	})

	result, err := svc.ListArticles(ctx, 1, 10, nil, "", "", "", nil)
	if err != nil {
		t.Fatalf("ListArticles failed: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Expected total 2, got %d", result.Total)
	}
}

func TestArticleService_ListArticlesByFolderIDs(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	folderID := uint(100)
	_, _ = svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "文章",
		ArticleType: "markdown",
		FolderID:    &folderID,
		OwnerID:     1,
		OwnerType:   "admin",
	})

	result, err := svc.ListArticlesByFolderIDs(ctx, 1, 10, nil, "", "", "", []uint{100})
	if err != nil {
		t.Fatalf("ListArticlesByFolderIDs failed: %v", err)
	}
	if result == nil {
		t.Error("Expected non-nil result")
	}
}

func TestArticleService_GetMarkdownArticleContent(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello World",
	})

	content, err := svc.GetMarkdownArticleContent(ctx, article.ID)
	if err != nil {
		t.Fatalf("GetMarkdownArticleContent failed: %v", err)
	}
	if content.Content != "# Hello World" {
		t.Errorf("Expected content '# Hello World', got '%s'", content.Content)
	}
}

func TestArticleService_GetMarkdownArticleContent_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateRichTextArticle(ctx, &CreateRichTextArticleInput{
		Title:     "富文本",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "<p>Hello</p>",
	})

	_, err := svc.GetMarkdownArticleContent(ctx, article.ID)
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_UpdateMarkdownContent(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Old",
	})

	err := svc.UpdateMarkdownContent(ctx, article.ID, "# New")
	if err != nil {
		t.Fatalf("UpdateMarkdownContent failed: %v", err)
	}

	content, _ := svc.GetMarkdownArticleContent(ctx, article.ID)
	if content.Content != "# New" {
		t.Errorf("Expected content '# New', got '%s'", content.Content)
	}
}

func TestArticleService_UpdateMarkdownContent_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateRichTextArticle(ctx, &CreateRichTextArticleInput{
		Title:     "富文本",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "<p>Hello</p>",
	})

	err := svc.UpdateMarkdownContent(ctx, article.ID, "# New")
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_GetRichTextArticleContent(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateRichTextArticle(ctx, &CreateRichTextArticleInput{
		Title:     "富文本测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "<p>Hello</p>",
	})

	content, err := svc.GetRichTextArticleContent(ctx, article.ID)
	if err != nil {
		t.Fatalf("GetRichTextArticleContent failed: %v", err)
	}
	if content.Content != "<p>Hello</p>" {
		t.Errorf("Expected content '<p>Hello</p>', got '%s'", content.Content)
	}
}

func TestArticleService_GetRichTextArticleContent_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	_, err := svc.GetRichTextArticleContent(ctx, article.ID)
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_UpdateRichTextContent(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateRichTextArticle(ctx, &CreateRichTextArticleInput{
		Title:     "富文本测试",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "<p>Old</p>",
	})

	err := svc.UpdateRichTextContent(ctx, article.ID, "<p>New</p>")
	if err != nil {
		t.Fatalf("UpdateRichTextContent failed: %v", err)
	}

	content, _ := svc.GetRichTextArticleContent(ctx, article.ID)
	if content.Content != "<p>New</p>" {
		t.Errorf("Expected content '<p>New</p>', got '%s'", content.Content)
	}
}

func TestArticleService_UpdateRichTextContent_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	err := svc.UpdateRichTextContent(ctx, article.ID, "<p>New</p>")
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_GetTableArticleContent(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "表格测试",
		TableID:   "table-001",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{
			{"field": "name", "type": "string"},
		},
		ColumnOrder: []string{"name"},
		Data: []map[string]interface{}{
			{"name": "row1"},
		},
	})

	content, err := svc.GetTableArticleContent(ctx, article.ID)
	if err != nil {
		t.Fatalf("GetTableArticleContent failed: %v", err)
	}
	if len(content.Structure) != 1 {
		t.Errorf("Expected 1 structure item, got %d", len(content.Structure))
	}
}

func TestArticleService_GetTableArticleContent_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	_, err := svc.GetTableArticleContent(ctx, article.ID)
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_GetArticleByTableID(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "表格测试",
		TableID:   "unique-table-id",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{},
	})

	found, err := svc.GetArticleByTableID(ctx, "unique-table-id")
	if err != nil {
		t.Fatalf("GetArticleByTableID failed: %v", err)
	}
	if found.ID != article.ID {
		t.Errorf("Expected article ID %d, got %d", article.ID, found.ID)
	}
}

func TestArticleService_GetArticleByTableID_Empty(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	_, err := svc.GetArticleByTableID(ctx, "")
	if err != articleErrors.ErrTableIDEmpty {
		t.Errorf("Expected ErrTableIDEmpty, got %v", err)
	}
}

func TestArticleService_GetArticleByTableID_NotFound(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	_, err := svc.GetArticleByTableID(ctx, "non-existent")
	if err != articleErrors.ErrTableNotFound {
		t.Errorf("Expected ErrTableNotFound, got %v", err)
	}
}

func TestArticleService_UpdateTableStructure(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "表格测试",
		TableID:   "table-001",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{
			{"field": "name", "type": "string"},
		},
	})

	newStructure := []map[string]interface{}{
		{"field": "name", "type": "string"},
		{"field": "age", "type": "number"},
	}
	err := svc.UpdateTableStructure(ctx, article.ID, newStructure)
	if err != nil {
		t.Fatalf("UpdateTableStructure failed: %v", err)
	}

	content, _ := svc.GetTableArticleContent(ctx, article.ID)
	if len(content.Structure) != 2 {
		t.Errorf("Expected 2 structure items, got %d", len(content.Structure))
	}
}

func TestArticleService_UpdateTableStructure_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	err := svc.UpdateTableStructure(ctx, article.ID, []map[string]interface{}{})
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_SaveTableRows(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "表格测试",
		TableID:   "table-001",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{},
	})

	rows := []map[string]interface{}{
		{"name": "row1"},
		{"name": "row2"},
	}
	err := svc.SaveTableRows(ctx, article.ID, rows)
	if err != nil {
		t.Fatalf("SaveTableRows failed: %v", err)
	}
}

func TestArticleService_SaveTableRows_TypeMismatch(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, _ := svc.CreateMarkdownArticle(ctx, &CreateMarkdownArticleInput{
		Title:     "Markdown",
		OwnerID:   1,
		OwnerType: "admin",
		Content:   "# Hello",
	})

	err := svc.SaveTableRows(ctx, article.ID, []map[string]interface{}{})
	if err != articleErrors.ErrArticleTypeMismatch {
		t.Errorf("Expected ErrArticleTypeMismatch, got %v", err)
	}
}

func TestArticleService_CountByFolder(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	folderID := uint(100)
	_, _ = svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "文章1",
		ArticleType: "markdown",
		FolderID:    &folderID,
		OwnerID:     1,
		OwnerType:   "admin",
	})
	_, _ = svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "文章2",
		ArticleType: "markdown",
		FolderID:    &folderID,
		OwnerID:     1,
		OwnerType:   "admin",
	})

	count, err := svc.CountByFolder(ctx, 100)
	if err != nil {
		t.Fatalf("CountByFolder failed: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}
}

func TestArticleService_ListByFolder(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	folderID := uint(100)
	_, _ = svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "文章1",
		ArticleType: "markdown",
		FolderID:    &folderID,
		OwnerID:     1,
		OwnerType:   "admin",
	})

	articles, err := svc.ListByFolder(ctx, 100)
	if err != nil {
		t.Fatalf("ListByFolder failed: %v", err)
	}
	if len(articles) != 1 {
		t.Errorf("Expected 1 article, got %d", len(articles))
	}
}

func TestArticleService_DeleteArticle_NotFound(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	err := svc.DeleteArticle(ctx, 9999)
	if err != articleErrors.ErrArticleNotFound {
		t.Errorf("Expected ErrArticleNotFound, got %v", err)
	}
}

func TestArticleService_MoveToFolder_NotFound(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	folderID := uint(100)
	err := svc.MoveToFolder(ctx, 9999, &folderID)
	if err != articleErrors.ErrArticleNotFound {
		t.Errorf("Expected ErrArticleNotFound, got %v", err)
	}
}

func TestArticleService_MoveToFolder_SameFolder(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	folderID := uint(100)
	article, _ := svc.CreateArticle(ctx, &CreateArticleInput{
		Title:       "文章",
		ArticleType: "markdown",
		FolderID:    &folderID,
		OwnerID:     1,
		OwnerType:   "admin",
	})

	err := svc.MoveToFolder(ctx, article.ID, &folderID)
	if err != nil {
		t.Fatalf("MoveToFolder to same folder failed: %v", err)
	}
}

func TestArticleService_CreateTableArticle_NoData(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, err := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "空表格",
		TableID:   "empty-table",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{},
	})

	if err != nil {
		t.Fatalf("CreateTableArticle without data failed: %v", err)
	}
	if article.ArticleType != model.ArticleTypeTable {
		t.Errorf("Expected type 'table', got '%s'", article.ArticleType)
	}
}

func TestArticleService_CreateTableArticle_WithFilters(t *testing.T) {
	svc := createTestService()
	ctx := context.Background()

	article, err := svc.CreateTableArticle(ctx, &CreateTableArticleInput{
		Title:     "带过滤器表格",
		TableID:   "filter-table",
		OwnerID:   1,
		OwnerType: "admin",
		Structure: []map[string]interface{}{},
		Filters: []map[string]interface{}{
			{"field": "name", "operator": "eq", "value": "test"},
		},
	})

	if err != nil {
		t.Fatalf("CreateTableArticle with filters failed: %v", err)
	}
	if article.ArticleType != model.ArticleTypeTable {
		t.Errorf("Expected type 'table', got '%s'", article.ArticleType)
	}
}
