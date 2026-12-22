package article

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/samluiz/blog/common/pagination"
	"github.com/samluiz/blog/common/slug"
	"github.com/samluiz/blog/pkg/types"
	"github.com/samluiz/blog/pkg/user"
)

var allowedArticleOrderColumns = map[string]string{
	"id":           "id",
	"title":        "title",
	"created_at":   "created_at",
	"updated_at":   "updated_at",
	"published_at": "published_at",
}

func sanitizeOrder(orderBy, sortBy string) (string, string) {
	col, ok := allowedArticleOrderColumns[strings.ToLower(strings.TrimSpace(orderBy))]
	if !ok {
		col = "id"
	}
	dir := "ASC"
	if strings.EqualFold(strings.TrimSpace(sortBy), "DESC") {
		dir = "DESC"
	}
	return col, dir
}

type Repository interface {
	FindArticleById(id int) (*types.GetArticleOutput, error)
	FindArticlesByUserId(userId int, pagination pagination.Pagination) ([]*types.GetArticleOutput, int, error)
	CreateArticle(input *types.CreateArticleInput) (*types.GetArticleOutput, error)
	UpdateArticle(id int, input *types.UpdateArticleInput) (*types.GetArticleOutput, error)
	PublishArticle(id int, input *types.PublishArticleInput) (*types.GetArticleOutput, error)
	DeleteArticle(id int) error
	ArticleExists(id int) error
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db}
}

func (r *repository) FindArticleById(id int) (*types.GetArticleOutput, error) {
	var article types.GetArticleOutput
	err := r.db.Get(&article, "SELECT * FROM articles WHERE id = ?", id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, types.ErrArticleNotFound
		}
		return nil, err
	}
	return &article, nil
}

func (r *repository) FindArticlesByUserId(userId int, p pagination.Pagination) ([]*types.GetArticleOutput, int, error) {
	userRepo := user.NewRepository(r.db)

	if err := userRepo.UserExistsById(userId); err != nil {
		return nil, 0, err
	}

	var totalItems int
	if err := r.db.Get(&totalItems, "SELECT COUNT(*) FROM articles WHERE author_id = ?", userId); err != nil {
		return nil, 0, err
	}

	offset, limit, totalPages, orderBy, sortBy, err := p.GetValues(totalItems)
	if err != nil {
		return nil, totalPages, err
	}

	col, dir := sanitizeOrder(orderBy, sortBy)
	query := fmt.Sprintf("SELECT * FROM articles WHERE author_id = ? ORDER BY %s %s LIMIT ? OFFSET ?", col, dir)

	var articles []*types.GetArticleOutput
	if err := r.db.Select(&articles, query, userId, limit, offset); err != nil {
		return nil, 0, err
	}
	return articles, totalPages, nil
}

func (r *repository) CreateArticle(input *types.CreateArticleInput) (*types.GetArticleOutput, error) {
	userRepo := user.NewRepository(r.db)

	if err := userRepo.UserExistsById(input.AuthorID); err != nil {
		return nil, err
	}

	tagsString := strings.Join(input.Tags, ",")

	var publishedAt interface{}
	var isPublishedInt int
	visibility := types.PRIVATE

	if input.IsPublished {
		isPublishedInt = 1
		publishedAt = time.Now()
		visibility = types.PUBLIC
	}

	slugID := slug.GenerateSlugId()
	slugVal := slug.GenerateSlug(input.Title, slugID)

	res, err := r.db.Exec(
		"INSERT INTO articles (title, slug, slug_id, content, tags, author_id, visibility, is_published, published_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		input.Title, slugVal, slugID, input.Content, tagsString, input.AuthorID, visibility, isPublishedInt, publishedAt,
	)
	if err != nil {
		return nil, err
	}

	idCreated, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	var article types.GetArticleOutput
	if err := r.db.Get(&article, "SELECT * FROM articles WHERE id = ?", idCreated); err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *repository) UpdateArticle(id int, input *types.UpdateArticleInput) (*types.GetArticleOutput, error) {
	articleToBeUpdated, err := r.FindArticleById(id)
	if err != nil {
		return nil, err
	}

	slugVal := slug.GenerateSlug(input.Title, articleToBeUpdated.SlugID)
	tagsString := strings.Join(input.Tags, ",")

	_, err = r.db.Exec(
		"UPDATE articles SET title = ?, slug = ?, content = ?, tags = ?, updated_at = ? WHERE id = ?",
		input.Title, slugVal, input.Content, tagsString, time.Now(), id,
	)
	if err != nil {
		return nil, err
	}

	var article types.GetArticleOutput
	if err := r.db.Get(&article, "SELECT * FROM articles WHERE id = ?", id); err != nil {
		if err == sql.ErrNoRows {
			return nil, types.ErrArticleNotFound
		}
		return nil, err
	}
	return &article, nil
}

func (r *repository) PublishArticle(id int, input *types.PublishArticleInput) (*types.GetArticleOutput, error) {
	if err := r.ArticleExists(id); err != nil {
		return nil, err
	}

	visibility := types.PUBLIC
	now := time.Now()

	_, err := r.db.Exec(
		"UPDATE articles SET is_published = ?, published_at = ?, visibility = ?, updated_at = ? WHERE id = ?",
		input.IsPublished, now, visibility, now, id,
	)
	if err != nil {
		return nil, err
	}

	var article types.GetArticleOutput
	if err := r.db.Get(&article, "SELECT * FROM articles WHERE id = ?", id); err != nil {
		if err == sql.ErrNoRows {
			return nil, types.ErrArticleNotFound
		}
		return nil, err
	}
	return &article, nil
}

func (r *repository) DeleteArticle(id int) error {
	if err := r.ArticleExists(id); err != nil {
		return err
	}

	_, err := r.db.Exec("DELETE FROM articles WHERE id = ?", id)
	return err
}

func (r *repository) ArticleExists(id int) error {
	var count int
	if err := r.db.Get(&count, "SELECT COUNT(*) FROM articles WHERE id = ?", id); err != nil {
		return err
	}
	if count == 0 {
		return types.ErrArticleNotFound
	}
	return nil
}
