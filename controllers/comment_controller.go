package controllers

import (
	"net/http"
	"strconv"

	"blog.io/models"
	"blog.io/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
	"time"
)

type CommentController struct {
	db *gorm.DB
}

func NewCommentController(db *gorm.DB) *CommentController {
	return &CommentController{db: db}
}

// 创建评论
// @Summary 创建评论
// @Description 创建新的评论或回复
// @Tags 评论
// @Accept json
// @Produce json
// @Param input body services.CreateCommentRequest true "评论信息"
// @Success 201 {object} CommentResponse "评论创建成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 404 {object} ErrorResponse "文章不存在"
// @Failure 429 {object} ErrorResponse "评论频率限制"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/comments [post]
func (cc *CommentController) CreateComment(c *gin.Context) {
	var req services.CreateCommentRequest
	
	// 绑定请求数据
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 从上下文中获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	// 创建评论
	comment, err := services.CreateComment(&req, cc.db, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		errorMsg := err.Error()

		// 根据错误类型设置不同的状态码
		switch {
		case errorMsg == "文章不存在或未发布":
			statusCode = http.StatusNotFound
		case errorMsg == "评论过于频繁，请稍后再试":
			statusCode = http.StatusTooManyRequests
		case strings.Contains(errorMsg, "评论内容"):
			statusCode = http.StatusBadRequest
		case strings.Contains(errorMsg, "父评论"):
			statusCode = http.StatusBadRequest
		}

		c.JSON(statusCode, ErrorResponse{
			Code:    statusCode,
			Message: errorMsg,
		})
		return
	}

	// 构建响应
	response := CommentResponse{
		ID:         comment.ID,
		Content:    comment.Content,
		AuthorName: comment.AuthorName,
		AuthorURL:  comment.AuthorURL,
		CreatedAt:  comment.CreatedAt,
		Status:     comment.Status,
	}

	c.JSON(http.StatusCreated, SuccessResponse{
		Code:    http.StatusCreated,
		Message: "评论提交成功",
		Data:    response,
	})
}

// 获取文章评论列表
// @Summary 获取文章评论列表
// @Description 获取指定文章的所有评论（树形结构）
// @Tags 评论
// @Accept json
// @Produce json
// @Param post_id query integer true "文章ID"
// @Success 200 {object} SuccessResponse "获取成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 404 {object} ErrorResponse "文章不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Router /api/comments [get]
func (cc *CommentController) GetComments(c *gin.Context) {
	postIDStr := c.Query("post_id")
	if postIDStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "文章ID不能为空",
		})
		return
	}

	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "文章ID格式错误",
		})
		return
	}

	// 验证文章是否存在
	var post models.Post
	if err := cc.db.Where("id = ?", postID).First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "文章不存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "查询文章失败",
		})
		return
	}

	// 获取评论列表
	comments, err := services.GetPostComments(uint(postID), cc.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取评论失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "获取评论成功",
		Data:    comments,
	})
}

// 删除评论
// @Summary 删除评论
// @Description 删除指定的评论（仅评论作者或管理员可删除）
// @Tags 评论
// @Accept json
// @Produce json
// @Param id path integer true "评论ID"
// @Success 200 {object} SuccessResponse "删除成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 403 {object} ErrorResponse "无权限"
// @Failure 404 {object} ErrorResponse "评论不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/comments/{id} [delete]
func (cc *CommentController) DeleteComment(c *gin.Context) {
	commentIDStr := c.Param("id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "评论ID格式错误",
		})
		return
	}

	// 从上下文中获取用户ID和角色
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: "用户未登录",
		})
		return
	}

	userRole, _ := c.Get("userRole") // 假设在认证中间件中设置了用户角色

	// 查询评论
	var comment models.Comment
	if err := cc.db.First(&comment, commentID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "评论不存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "查询评论失败",
		})
		return
	}

	// 检查权限（评论作者或管理员可删除）
	isAdmin := userRole == "admin"
	isAuthor := comment.AuthorEmail == getCurrentUserEmail(c) // 需要实现获取当前用户邮箱的函数

	if !isAdmin && !isAuthor {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Code:    http.StatusForbidden,
			Message: "无权限删除该评论",
		})
		return
	}

	// 软删除评论（如果模型有DeletedAt字段）
	if err := cc.db.Delete(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "删除评论失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "评论删除成功",
	})
}

// 审核评论（管理员功能）
// @Summary 审核评论
// @Description 审核评论（批准或拒绝）
// @Tags 评论
// @Accept json
// @Produce json
// @Param id path integer true "评论ID"
// @Param input body ApproveCommentRequest true "审核信息"
// @Success 200 {object} SuccessResponse "审核成功"
// @Failure 400 {object} ErrorResponse "请求参数错误"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 403 {object} ErrorResponse "无权限"
// @Failure 404 {object} ErrorResponse "评论不存在"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/admin/comments/{id}/approve [patch]
func (cc *CommentController) ApproveComment(c *gin.Context) {
	// 检查用户权限（管理员）
	userRole, exists := c.Get("userRole")
	if !exists || userRole != "admin" {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Code:    http.StatusForbidden,
			Message: "需要管理员权限",
		})
		return
	}

	commentIDStr := c.Param("id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "评论ID格式错误",
		})
		return
	}

	var req ApproveCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 更新评论状态
	var comment models.Comment
	if err := cc.db.First(&comment, commentID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "评论不存在",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "查询评论失败",
		})
		return
	}

	// 更新状态
	if err := cc.db.Model(&comment).Update("status", req.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "更新评论状态失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "评论审核成功",
		Data:    comment,
	})
}

// 获取待审核评论列表（管理员功能）
// @Summary 获取待审核评论列表
// @Description 获取所有待审核的评论（管理员专用）
// @Tags 评论
// @Accept json
// @Produce json
// @Success 200 {object} SuccessResponse "获取成功"
// @Failure 401 {object} ErrorResponse "未授权"
// @Failure 403 {object} ErrorResponse "无权限"
// @Failure 500 {object} ErrorResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/admin/comments/pending [get]
func (cc *CommentController) GetPendingComments(c *gin.Context) {
	// 检查用户权限（管理员）
	userRole, exists := c.Get("userRole")
	if !exists || userRole != "admin" {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Code:    http.StatusForbidden,
			Message: "需要管理员权限",
		})
		return
	}

	var comments []models.Comment
	if err := cc.db.Where("status = ?", "pending").Order("created_at DESC").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "获取待审核评论失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Code:    http.StatusOK,
		Message: "获取待审核评论成功",
		Data:    comments,
	})
}

// 响应结构体
type SuccessResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type CommentResponse struct {
	ID         uint              `json:"id"`
	Content    string            `json:"content"`
	AuthorName string            `json:"author_name"`
	AuthorURL  string            `json:"author_url,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	Status     string            `json:"status,omitempty"`
	Replies    []CommentResponse `json:"replies,omitempty"`
}

type ApproveCommentRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected"`
}

// 辅助函数
func getCurrentUserEmail(c *gin.Context) string {
	// 从上下文中获取用户邮箱
	// 这里需要根据你的认证系统实现
	userEmail, _ := c.Get("userEmail")
	return userEmail.(string)
}