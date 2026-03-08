package do

import (
	"github.com/KOMKZ/go-yogan-domain-article/repository"
	"github.com/KOMKZ/go-yogan-domain-article/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
)

func ProvideArticleService(i do.Injector) (*service.ArticleService, error) {
	articleRepo, err := do.Invoke[repository.ArticleRepository](i)
	if err != nil {
		return nil, err
	}
	markdownRepo, err := do.Invoke[repository.MarkdownArticleRepository](i)
	if err != nil {
		return nil, err
	}
	richTextRepo, err := do.Invoke[repository.RichTextArticleRepository](i)
	if err != nil {
		return nil, err
	}
	tableRepo, err := do.Invoke[repository.TableArticleRepository](i)
	if err != nil {
		return nil, err
	}
	tableRowRepo, err := do.Invoke[repository.TableArticleRowRepository](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "article")

	return service.NewArticleService(articleRepo, markdownRepo, richTextRepo, tableRepo, tableRowRepo, log), nil
}

func ProvideArticleServiceWithDispatcher(dispatcher service.EventDispatcher) func(i do.Injector) (*service.ArticleService, error) {
	return func(i do.Injector) (*service.ArticleService, error) {
		articleRepo, err := do.Invoke[repository.ArticleRepository](i)
		if err != nil {
			return nil, err
		}
		markdownRepo, err := do.Invoke[repository.MarkdownArticleRepository](i)
		if err != nil {
			return nil, err
		}
		richTextRepo, err := do.Invoke[repository.RichTextArticleRepository](i)
		if err != nil {
			return nil, err
		}
		tableRepo, err := do.Invoke[repository.TableArticleRepository](i)
		if err != nil {
			return nil, err
		}
		tableRowRepo, err := do.Invoke[repository.TableArticleRowRepository](i)
		if err != nil {
			return nil, err
		}
		log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "article")

		return service.NewArticleServiceWithDispatcher(articleRepo, markdownRepo, richTextRepo, tableRepo, tableRowRepo, dispatcher, log), nil
	}
}
