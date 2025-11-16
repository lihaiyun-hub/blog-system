package controllers

import (
	"net/http"
	"strconv"

	"blog.io/dto/post"
	"blog.io/models"
	"blog.io/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PostController 文章控制器
type PostController struct {
	db *gorm.DB
}

// NewPostController 创建文章控制器实例
func NewPostController(db *gorm.DB) *PostController {
	return &PostController{db: db}
}

// CreatePost 创建文章接口
// @Summary 创建文章
// @Description 创建新的文章
// @Tags 文章
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body post.CreatePostRequest true "文章信息"
// @Success 201 {object} SuccessResponse "创建成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/posts [post]
func (pc *PostController) CreatePost(c *gin.Context) {
	// 1. 接收并绑定JSON请求数据
	var req post.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 2. 从上下文中获取用户ID（中间件已设置）
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	// 3. 调用服务层处理业务逻辑
	postModel, err := services.CreatePost(&req, pc.db, userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	
	// 5. 返回JSON响应
	c.JSON(http.StatusCreated, SuccessResponse{
		Code:    http.StatusCreated,
		Message: "文章创建成功",
		Data:    postModel,
	})
}

// GetPostDetail 获取文章详情接口
// @Summary 获取文章详情
// @Description 根据ID获取文章详细信息
// @Tags 文章
// @Accept json
// @Produce json
// @Param id path int true "文章ID"
// @Success 200 {object} SuccessResponse "获取成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 404 {object} ErrorResponse "文章不存在"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/posts/{id} [get]
func (pc *PostController) GetPostDetail(c *gin.Context) {
	// 1. 获取路径参数
	postID := c.Param("id")
	
	// 2. 转换参数类型
	id, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的文章ID",
		})
		return
	}

	// 3. 调用服务层获取文章详情
	postDetail, err := services.GetPostDetail(uint(id), pc.db)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		})
		return
	}

	// 4. 返回JSON响应
	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "获取文章详情成功",
		Data:    postDetail,
	})
}

// GetPosts 获取文章列表接口
// @Summary 获取文章列表
// @Description 获取分页的文章列表
// @Tags 文章
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "页大小" default(10)
// @Success 200 {object} SuccessResponse "获取成功"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/posts [get]
func (pc *PostController) GetPosts(c *gin.Context) {
	// 1. 绑定查询参数
	var pagination services.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 2. 调用服务层获取文章列表
	response, err := services.GetPosts(pc.db, pagination)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取文章列表失败",
		})
		return
	}

	// 3. 返回JSON响应
	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "获取文章列表成功",
		Data:    response,
	})
}

// UpdatePost 更新文章接口
// @Summary 更新文章
// @Description 更新文章信息
// @Tags 文章
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "文章ID"
// @Param request body post.UpdatePostRequest true "更新信息"
// @Success 200 {object} SuccessResponse "更新成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 403 {object} ErrorResponse "无权操作"
// @Failure 404 {object} ErrorResponse "文章不存在"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/posts/{id} [put]
func (pc *PostController) UpdatePost(c *gin.Context) {
	// 1. 获取路径参数
	postID := c.Param("id")
	
	// 2. 转换参数类型
	id, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的文章ID",
		})
		return
	}

	// 3. 接收并绑定JSON请求数据
	var req post.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 4. 从上下文中获取用户ID（中间件已设置）
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	// 5. 调用服务层更新文章
	if err := services.UpdatePost(uint(id), &req, pc.db, userID.(uint)); err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "文章不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无权修改此文章" {
			statusCode = http.StatusForbidden
		}
		
		c.JSON(statusCode, ErrorResponse{
			Code:    statusCode,
			Message: err.Error(),
		})
		return
	}

	// 6. 返回成功响应
	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "文章更新成功",
	})
}

// DeletePost 删除文章接口
// @Summary 删除文章
// @Description 软删除文章（移动到回收站）
// @Tags 文章
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "文章ID"
// @Success 200 {object} SuccessResponse "删除成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 403 {object} ErrorResponse "无权操作"
// @Failure 404 {object} ErrorResponse "文章不存在"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/posts/{id} [delete]
func (pc *PostController) DeletePost(c *gin.Context) {
	// 1. 获取路径参数
	postID := c.Param("id")
	
	// 2. 转换参数类型
	id, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的文章ID",
		})
		return
	}

	// 3. 从上下文中获取用户ID（中间件已设置）
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	// 4. 调用服务层删除文章
	if err := services.SoftDeletePost(uint(id), pc.db, userID.(uint)); err != nil {
		statusCode := http.StatusBadRequest
		if err.Error() == "文章不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无权删除此文章" {
			statusCode = http.StatusForbidden
		}
		
		c.JSON(statusCode, ErrorResponse{
			Code:    statusCode,
			Message: err.Error(),
		})
		return
	}

	// 5. 返回成功响应
	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "文章删除成功",
	})
}

// GetUserPosts 获取用户文章列表接口
// @Summary 获取用户文章列表
// @Description 获取当前登录用户的文章列表
// @Tags 文章
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "页大小" default(10)
// @Success 200 {object} SuccessResponse "获取成功"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 500 {object} ErrorResponse "服务器错误"
// @Router /api/my-posts [get]
func (pc *PostController) GetUserPosts(c *gin.Context) {
	// 1. 从上下文中获取用户ID（中间件已设置）
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	// 2. 绑定查询参数
	var pagination services.Pagination
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 3. 查询用户的文章
	var posts []models.Post
	var total int64

	offset := (pagination.Page - 1) * pagination.PageSize

	// 查询总数
	pc.db.Model(&models.Post{}).Where("user_id = ?", userID.(uint)).Count(&total)

	// 查询列表
	err := pc.db.
		Where("user_id = ?", userID.(uint)).
		Select("id, title, excerpt, slug, status, comment_status, comment_count, created_at, updated_at, published_at, user_id").
		Order("created_at DESC").
		Offset(offset).
		Limit(pagination.PageSize).
		Find(&posts).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取文章列表失败",
		})
		return
	}

	// 4. 构建响应数据
	var postResponses []post.PostResponse
	for _, p := range posts {
		postResponses = append(postResponses, post.PostResponse{
			ID:            p.ID,
			Title:         p.Title,
			Excerpt:       p.Excerpt,
			Slug:          p.Slug,
			Status:        p.Status,
			CommentStatus: p.CommentStatus,
			CommentCount:  p.CommentCount,
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
			PublishedAt:   p.PublishedAt,
			AuthorID:      p.UserID,
		})
	}

	// 计算总页数
	totalPages := (int(total) + pagination.PageSize - 1) / pagination.PageSize

	// 5. 返回JSON响应
	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "获取用户文章列表成功",
		Data: gin.H{
			"posts":       postResponses,
			"total":       total,
			"page":        pagination.Page,
			"page_size":   pagination.PageSize,
			"total_pages": totalPages,
		},
	})
}



