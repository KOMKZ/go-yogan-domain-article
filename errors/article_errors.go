package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleArticle = 25

var (
	ErrArticleNotFound = errcode.Register(errcode.New(
		ModuleArticle, 1001, "article",
		"error.article.not_found", "文章不存在",
		http.StatusNotFound,
	))
	ErrArticleDeleted = errcode.Register(errcode.New(
		ModuleArticle, 1002, "article",
		"error.article.deleted", "文章已删除",
		http.StatusNotFound,
	))
	ErrInvalidArticleType = errcode.Register(errcode.New(
		ModuleArticle, 1003, "article",
		"error.article.invalid_type", "无效的文章类型",
		http.StatusBadRequest,
	))
	ErrArticleTypeMismatch = errcode.Register(errcode.New(
		ModuleArticle, 1004, "article",
		"error.article.type_mismatch", "文章类型不匹配",
		http.StatusBadRequest,
	))
	ErrTableNotFound = errcode.Register(errcode.New(
		ModuleArticle, 1005, "article",
		"error.article.table_not_found", "表格不存在",
		http.StatusNotFound,
	))
	ErrTableIDEmpty = errcode.Register(errcode.New(
		ModuleArticle, 1006, "article",
		"error.article.table_id_empty", "表格ID不能为空",
		http.StatusBadRequest,
	))
)
