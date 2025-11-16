package services

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"blog.io/dto/post"
	"blog.io/models"
	"gorm.io/gorm"
)

// 创建文章
func CreatePost(req *post.CreatePostRequest, db *gorm.DB, userID uint) (*models.Post, error) {
	

	// 1. 校验文章数据
	if err := validatePostData(req); err != nil {
		return 	nil, err
	}

	// 2. 生成唯一的Slug
	slug, err := generateUniqueSlug(db, req.Title)
	if err != nil {
		return  nil, fmt.Errorf("生成文章链接失败: %w", err)
	}

	// 3. 设置发布时间（如果状态是 published）
	var publishedAt *time.Time
	if req.Status == "published" {
		now := time.Now()
		publishedAt = &now
	}

	// 4. 创建文章模型
	postModel := &models.Post{
		Title:         req.Title,
		Content:       req.Content,
		Excerpt:       req.Excerpt,
		Slug:          slug,
		Status:        req.Status,
		CommentStatus: "open", // 默认开启评论
		CommentCount:  0,      // 初始评论数为0
		PublishedAt:   publishedAt,
		UserID:        userID, // 设置作者ID
	}

	// 5. 保存到数据库
	if err := db.Create(postModel).Error; err != nil {
		return  nil, fmt.Errorf("创建文章失败: %w", err)
	}

	return postModel, nil

}

// 验证文章数据
func validatePostData(post *post.CreatePostRequest) error {
	// 验证标题
	if strings.TrimSpace(post.Title) == "" {
		return fmt.Errorf("文章标题不能为空")
	}
	if len(post.Title) < 5 {
		return fmt.Errorf("文章标题至少需要5个字符")
	}
	if len(post.Title) > 200 {
		return fmt.Errorf("文章标题不能超过200个字符")
	}

	// 验证内容
	if strings.TrimSpace(post.Content) == "" {
		return fmt.Errorf("文章内容不能为空")
	}
	if len(post.Content) < 10 {
		return fmt.Errorf("文章内容至少需要10个字符")
	}

	// 验证状态
	validStatuses := map[string]bool{
		"draft":     true,
		"published": true,
		"archived":  true,
	}
	if !validStatuses[post.Status] {
		post.Status = "draft" // 设置默认值
	}

	return nil
}

// 生成唯一的Slug
func generateUniqueSlug(db *gorm.DB, title string) (string, error) {
	baseSlug := generateSlug(title)
	slug := baseSlug

	// 检查是否已存在，如果存在则添加数字后缀
	for i := 1; ; i++ {
		var count int64
		err := db.Model(&models.Post{}).Where("slug = ?", slug).Count(&count).Error
		if err != nil {
			return "", err
		}

		if count == 0 {
			break // 找到唯一的slug
		}

		// 添加数字后缀
		slug = fmt.Sprintf("%s-%d", baseSlug, i)

		// 防止无限循环（安全限制）
		if i > 100 {
			return "", fmt.Errorf("无法生成唯一的文章链接")
		}
	}

	return slug, nil
}

// 生成基础的Slug
func generateSlug(title string) string {
	// 转换为小写
	slug := strings.ToLower(title)

	// 替换空格为连字符
	slug = strings.ReplaceAll(slug, " ", "-")

	// 移除非字母数字字符（保留连字符）
	reg := regexp.MustCompile(`[^a-z0-9\-]`)
	slug = reg.ReplaceAllString(slug, "")

	// 移除多余的连字符
	reg = regexp.MustCompile(`\-+`)
	slug = reg.ReplaceAllString(slug, "-")

	// 移除开头和结尾的连字符
	slug = strings.Trim(slug, "-")

	return slug
}

// 获取单个文章的详情信息
// 获取单个文章的详情信息（不加载用户信息）
func GetPostDetail(postID uint, db *gorm.DB) (*models.Post, error) {
	var post models.Post

	err := db.
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "approved").Order("created_at DESC")
		}).
		Preload("Comments.Replies", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "approved").Order("created_at ASC")
		}).
		Where("id = ?", postID).
		First(&post).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("文章不存在")
	} else if err != nil {
		return nil, fmt.Errorf("查询文章失败: %w", err)
	}

	return &post, nil
}

// 获取所有文章列表
// 分页参数
type Pagination struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// 文章列表响应
type PostsResponse struct {
	Posts      []PostSummary `json:"posts"`
	Total      int64         `json:"total"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	TotalPages int           `json:"total_pages"`
}

// 文章摘要信息（用于列表显示）
type PostSummary struct {
	ID            uint       `json:"id"`
	Title         string     `json:"title"`
	Excerpt       string     `json:"excerpt"`
	Slug          string     `json:"slug"`
	Status        string     `json:"status"`
	CommentStatus string     `json:"comment_status"`
	CommentCount  int        `json:"comment_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	AuthorID      uint       `json:"author_id"`
	AuthorName    string     `json:"author_name"`
}

// 获取所有文章列表（带分页）
func GetPosts(db *gorm.DB, pagination Pagination) (*PostsResponse, error) {
	// 设置默认分页参数
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PageSize <= 0 {
		pagination.PageSize = 10
	}
	if pagination.PageSize > 100 {
		pagination.PageSize = 100 // 限制最大页大小
	}

	offset := (pagination.Page - 1) * pagination.PageSize

	// 查询文章总数
	var total int64
	err := db.Model(&models.Post{}).Count(&total).Error
	if err != nil {
		return nil, fmt.Errorf("查询文章总数失败: %w", err)
	}

	// 查询文章列表
	var posts []models.Post
	err = db.
		Select("id, title, excerpt, slug, status, comment_status, comment_count, created_at, updated_at, published_at, user_id").
		Order("created_at DESC").
		Offset(offset).
		Limit(pagination.PageSize).
		Find(&posts).Error

	if err != nil {
		return nil, fmt.Errorf("查询文章列表失败: %w", err)
	}

	// 获取作者信息
	postSummaries, err := getPostSummariesWithAuthors(db, posts)
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := (int(total) + pagination.PageSize - 1) / pagination.PageSize

	response := &PostsResponse{
		Posts:      postSummaries,
		Total:      total,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		TotalPages: totalPages,
	}

	return response, nil
}

// 获取文章摘要和作者信息
func getPostSummariesWithAuthors(db *gorm.DB, posts []models.Post) ([]PostSummary, error) {
	if len(posts) == 0 {
		return []PostSummary{}, nil
	}

	// 收集用户ID
	userIDs := make([]uint, len(posts))
	for i, post := range posts {
		userIDs[i] = post.UserID
	}

	// 批量查询用户信息
	var users []models.User
	err := db.Select("id, username").Where("id IN ?", userIDs).Find(&users).Error
	if err != nil {
		return nil, err
	}

	// 创建用户ID到用户名的映射
	userMap := make(map[uint]string)
	for _, user := range users {
		userMap[user.ID] = user.Username
	}

	// 构建响应数据
	var summaries []PostSummary
	for _, post := range posts {
		summary := PostSummary{
			ID:            post.ID,
			Title:         post.Title,
			Excerpt:       post.Excerpt,
			Slug:          post.Slug,
			Status:        post.Status,
			CommentStatus: post.CommentStatus,
			CommentCount:  post.CommentCount,
			CreatedAt:     post.CreatedAt,
			UpdatedAt:     post.UpdatedAt,
			PublishedAt:   post.PublishedAt,
			AuthorID:      post.UserID,
			AuthorName:    userMap[post.UserID],
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// 更新文章信息
func UpdatePost(postID uint, req *post.UpdatePostRequest, db *gorm.DB, userID uint) error {
	// 1. 检查文章是否存在且用户有权限修改
	var existingPost models.Post
	err := db.First(&existingPost, postID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("文章不存在")
	} else if err != nil {
		return fmt.Errorf("查询文章失败: %w", err)
	}

	// 检查权限：用户只能修改自己的文章
	if existingPost.UserID != userID {
		return fmt.Errorf("无权修改此文章")
	}

	// 2. 验证更新数据
	if err := validateUpdatePostRequest(req); err != nil {
		return err
	}

	// 3. 构建更新数据
	updates := make(map[string]interface{})

	if req.Title != nil {
		updates["title"] = *req.Title
		// 如果标题改变，重新生成slug
		if *req.Title != existingPost.Title {
			slug, err := generateUniqueSlug(db, *req.Title)
			if err != nil {
				return fmt.Errorf("生成文章链接失败: %w", err)
			}
			updates["slug"] = slug
		}
	}

	if req.Content != nil {
		updates["content"] = *req.Content
	}

	if req.Excerpt != nil {
		updates["excerpt"] = *req.Excerpt
	}

	if req.Status != nil {
		updates["status"] = *req.Status

		// 如果状态变为published且之前不是published，设置发布时间
		if *req.Status == "published" && existingPost.Status != "published" {
			now := time.Now()
			updates["published_at"] = &now
		}

		// 如果状态从published变为其他状态，清空发布时间
		if *req.Status != "published" && existingPost.Status == "published" {
			updates["published_at"] = nil
		}
	}

	// 总是更新updated_at
	updates["updated_at"] = time.Now()

	// 4. 执行更新
	result := db.Model(&models.Post{}).Where("id = ?", postID).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新文章失败: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("文章未更新")
	}

	return nil
}

// 验证更新请求数据
func validateUpdatePostRequest(req *post.UpdatePostRequest) error {
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return fmt.Errorf("文章标题不能为空")
		}
		if len(title) < 5 {
			return fmt.Errorf("文章标题至少需要5个字符")
		}
		if len(title) > 200 {
			return fmt.Errorf("文章标题不能超过200个字符")
		}
		*req.Title = title
	}

	if req.Content != nil {
		content := strings.TrimSpace(*req.Content)
		if content == "" {
			return fmt.Errorf("文章内容不能为空")
		}
		if len(content) < 10 {
			return fmt.Errorf("文章内容至少需要10个字符")
		}
		*req.Content = content
	}

	if req.Excerpt != nil {
		excerpt := strings.TrimSpace(*req.Excerpt)
		if len(excerpt) > 500 {
			return fmt.Errorf("文章摘要不能超过500个字符")
		}
		*req.Excerpt = excerpt
	}

	if req.Status != nil {
		validStatuses := map[string]bool{
			"draft":     true,
			"published": true,
			"archived":  true,
		}
		if !validStatuses[*req.Status] {
			return fmt.Errorf("无效的文章状态")
		}
	}

	return nil
}

// 软删除文章（移动到回收站）
func SoftDeletePost(postID uint, db *gorm.DB, userID uint) error {
	// 检查文章是否存在且用户有权限
	var post models.Post
	err := db.First(&post, postID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("文章不存在")
	} else if err != nil {
		return fmt.Errorf("查询文章失败: %w", err)
	}

	if post.UserID != userID {
		return fmt.Errorf("无权删除此文章")
	}

	// 更新状态为已删除（软删除）
	result := db.Model(&post).Update("status", "deleted")
	if result.Error != nil {
		return fmt.Errorf("删除文章失败: %w", result.Error)
	}

	return nil
}
