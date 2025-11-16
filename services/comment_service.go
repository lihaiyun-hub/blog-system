package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"blog.io/models"
	"gorm.io/gorm"
)

// 评论配置
type CommentConfig struct {
	AutoApprove       bool `json:"auto_approve"`        // 是否自动批准评论
	MaxCommentLength  int  `json:"max_comment_length"`  // 最大评论长度
	MinCommentLength  int  `json:"min_comment_length"`  // 最小评论长度
	EnableNestedReply bool `json:"enable_nested_reply"` // 是否启用嵌套回复
	MaxReplyDepth     int  `json:"max_reply_depth"`     // 最大回复深度
}

var commentConfig = CommentConfig{
	AutoApprove:       true, // 生产环境建议设为false进行审核
	MaxCommentLength:  1000,
	MinCommentLength:  1,
	EnableNestedReply: true,
	MaxReplyDepth:     3,
}

// 创建评论请求结构体
type CreateCommentRequest struct {
	PostID   uint   `json:"post_id" binding:"required"`
	Content  string `json:"content" binding:"required,min=1,max=1000"`
	ParentID *uint  `json:"parent_id,omitempty"` // 可选，用于回复评论
}

// 验证评论请求数据
func validateCommentRequest(req *CreateCommentRequest) error {
	// 验证内容
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return fmt.Errorf("评论内容不能为空")
	}
	if len(content) < 1 {
		return fmt.Errorf("评论内容太短")
	}
	if len(content) > 1000 {
		return fmt.Errorf("评论内容不能超过1000个字符")
	}

	// 验证不能回复自己（可选，根据业务需求）
	// 这个可以在创建评论时通过检查父评论的作者来实现

	return nil
}

// 创建评论（完整版）
func CreateComment(req *CreateCommentRequest, db *gorm.DB, userID uint) (*models.Comment, error) {
	// 1. 验证评论数据
	if err := validateCommentRequest(req); err != nil {
		return nil, err
	}

	// 2. 检查文章是否存在且允许评论
	var post models.Post
	err := db.Where("id = ? AND status = ?", req.PostID, "published").First(&post).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("文章不存在或未发布")
	} else if err != nil {
		return nil, fmt.Errorf("查询文章失败: %w", err)
	}

	// 检查文章是否允许评论（如果有相关字段）
	// if post.CommentStatus == "closed" {
	//     return nil, fmt.Errorf("该文章已关闭评论")
	// }

	// 3. 处理回复评论的逻辑
	if req.ParentID != nil {
		if err := validateReplyComment(req, db); err != nil {
			return nil, err
		}
	}

	// 4. 检查用户评论频率（防垃圾评论）
	if err := checkCommentRateLimit(userID, db); err != nil {
		return nil, err
	}

	// 5. 获取用户信息
	var user models.User
	err = db.Select("id, username, email, avatar").First(&user, userID).Error
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	// 6. 设置评论状态
	status := "pending"
	if commentConfig.AutoApprove {
		status = "approved"
	}

	// 7. 创建评论
	comment := &models.Comment{
		Content:     strings.TrimSpace(req.Content),
		AuthorName:  user.Username,
		AuthorEmail: user.Email,
		AuthorURL:   fmt.Sprintf("/users/%s", user.Username), // 可选：用户主页链接
		Status:      status,
		PostID:      req.PostID,
		ParentID:    req.ParentID,
	}

	// 8. 保存评论
	if err := db.Create(comment).Error; err != nil {
		return nil, fmt.Errorf("创建评论失败: %w", err)
	}

	// 9. 发送通知（可选，异步处理）
	go sendCommentNotification(comment, &post, db)

	return comment, nil
}

// 验证回复评论
func validateReplyComment(req *CreateCommentRequest, db *gorm.DB) error {
	var parentComment models.Comment
	err := db.Where("id = ? AND post_id = ?", *req.ParentID, req.PostID).First(&parentComment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("父评论不存在")
	} else if err != nil {
		return fmt.Errorf("查询父评论失败: %w", err)
	}

	// 检查父评论状态
	if parentComment.Status != "approved" {
		return fmt.Errorf("无法回复未审核通过的评论")
	}

	// 检查回复深度（防止无限嵌套）
	if commentConfig.EnableNestedReply && commentConfig.MaxReplyDepth > 0 {
		depth, err := getCommentDepth(*req.ParentID, db)
		if err != nil {
			return fmt.Errorf("检查评论深度失败: %w", err)
		}
		if depth >= commentConfig.MaxReplyDepth {
			return fmt.Errorf("评论嵌套深度已达到最大限制")
		}
	}

	return nil
}

// 获取评论深度
func getCommentDepth(commentID uint, db *gorm.DB) (int, error) {
	depth := 0
	currentID := commentID

	for depth < commentConfig.MaxReplyDepth+1 {
		var comment models.Comment
		err := db.Select("parent_id").First(&comment, currentID).Error
		if err != nil {
			return 0, err
		}

		if comment.ParentID == nil {
			break
		}

		depth++
		currentID = *comment.ParentID
	}

	return depth, nil
}

// 检查评论频率限制
func checkCommentRateLimit(userID uint, db *gorm.DB) error {
	// 检查最近1分钟内的评论数量
	var count int64
	oneMinuteAgo := time.Now().Add(-1 * time.Minute)

	err := db.Model(&models.Comment{}).
		Where("author_email IN (SELECT email FROM users WHERE id = ?) AND created_at > ?", userID, oneMinuteAgo).
		Count(&count).Error

	if err != nil {
		return fmt.Errorf("检查评论频率失败: %w", err)
	}

	// 限制1分钟内最多评论5次
	if count >= 5 {
		return fmt.Errorf("评论过于频繁，请稍后再试")
	}

	return nil
}

// 发送评论通知（异步）
func sendCommentNotification(comment *models.Comment, post *models.Post, db *gorm.DB) {
	// 通知文章作者
	fmt.Printf("新评论通知: 文章《%s》收到来自 %s 的评论\n", post.Title, comment.AuthorName)

	// 如果是回复评论，通知被回复的用户
	if comment.ParentID != nil {
		var parentComment models.Comment
		if err := db.First(&parentComment, *comment.ParentID).Error; err == nil {
			fmt.Printf("回复通知: %s 回复了 %s 的评论\n", comment.AuthorName, parentComment.AuthorName)
		}
	}

	// 这里可以集成邮件通知、站内信等
	// sendEmailNotification(post.UserID, comment)
}

// 获取评论列表
// 评论响应结构体
type CommentResponse struct {
	ID         uint              `json:"id"`
	Content    string            `json:"content"`
	AuthorName string            `json:"author_name"`
	AuthorURL  string            `json:"author_url,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	Replies    []CommentResponse `json:"replies,omitempty"`
}

// 获取某篇文章的所有评论列表（树形结构）
func GetPostComments(postID uint, db *gorm.DB) ([]CommentResponse, error) {
	// 1. 获取所有主评论（parent_id为null的评论）
	var mainComments []models.Comment
	err := db.
		Where("post_id = ? AND status = ? AND parent_id IS NULL", postID, "approved").
		Order("created_at DESC").
		Find(&mainComments).Error

	if err != nil {
		return nil, fmt.Errorf("获取评论失败: %w", err)
	}

	// 2. 构建树形结构的评论列表
	var comments []CommentResponse
	for _, comment := range mainComments {
		commentResp, err := buildCommentWithReplies(comment, db)
		if err != nil {
			return nil, err
		}
		comments = append(comments, commentResp)
	}

	return comments, nil
}

// 构建评论及其回复的树形结构
func buildCommentWithReplies(comment models.Comment, db *gorm.DB) (CommentResponse, error) {
	// 获取该评论的所有直接回复
	var replies []models.Comment
	err := db.
		Where("parent_id = ? AND status = ?", comment.ID, "approved").
		Order("created_at ASC").
		Find(&replies).Error

	if err != nil {
		return CommentResponse{}, fmt.Errorf("获取回复失败: %w", err)
	}

	// 构建回复列表
	var replyResponses []CommentResponse
	for _, reply := range replies {
		// 递归构建嵌套回复
		replyResp, err := buildCommentWithReplies(reply, db)
		if err != nil {
			return CommentResponse{}, err
		}
		replyResponses = append(replyResponses, replyResp)
	}

	return CommentResponse{
		ID:         comment.ID,
		Content:    comment.Content,
		AuthorName: comment.AuthorName,
		AuthorURL:  comment.AuthorURL,
		CreatedAt:  comment.CreatedAt,
		Replies:    replyResponses,
	}, nil
}
