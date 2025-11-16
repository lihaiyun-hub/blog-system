#!/bin/bash

# Blog System API 测试脚本
# 用法: bash test.sh

set -e

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
BASE_URL="http://localhost:8080/api"
VERBOSE=${VERBOSE:-false}

# 计数器
PASS=0
FAIL=0
TOTAL=0

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
    ((PASS++))
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
    ((FAIL++))
}

log_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

# 测试函数
test_case() {
    local name=$1
    local method=$2
    local endpoint=$3
    local data=$4
    local token=$5
    local expected_status=$6

    ((TOTAL++))

    log_info "测试 #$TOTAL: $name"

    local cmd="curl -s -X $method $BASE_URL$endpoint"

    if [ -n "$data" ]; then
        cmd="$cmd -H 'Content-Type: application/json' -d '$data'"
    fi

    if [ -n "$token" ]; then
        cmd="$cmd -H 'Authorization: Bearer $token'"
    fi

    cmd="$cmd -w '%{http_code}' -o /tmp/response.json"

    if [ "$VERBOSE" = "true" ]; then
        echo "命令: $cmd"
    fi

    local status=$(eval $cmd)

    if [ "$status" = "$expected_status" ]; then
        log_success "$name (HTTP $status)"
        if [ "$VERBOSE" = "true" ]; then
            cat /tmp/response.json | jq . 2>/dev/null || cat /tmp/response.json
            echo ""
        fi
        cat /tmp/response.json
    else
        log_error "$name (期望 HTTP $expected_status, 实际 HTTP $status)"
        if [ "$VERBOSE" = "true" ]; then
            cat /tmp/response.json | jq . 2>/dev/null || cat /tmp/response.json
            echo ""
        fi
    fi
}

# 提取响应中的值
extract_value() {
    local json=$1
    local key=$2
    echo $json | jq -r ".data.$key" 2>/dev/null || echo ""
}

# 检查服务是否运行
check_service() {
    log_info "检查服务健康状态..."
    if curl -s $BASE_URL/../health > /dev/null 2>&1; then
        log_success "服务运行正常"
    else
        log_error "服务未运行或无法访问"
        exit 1
    fi
}

# 主测试流程
main() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  Blog System API 自动化测试${NC}"
    echo -e "${BLUE}================================${NC}\n"

    check_service

    echo -e "\n${YELLOW}--- 测试场景 1: 用户管理 ---${NC}\n"

    # 注册用户
    REGISTER_DATA='{
        "username": "testuser_'$(date +%s%N)'",
        "email": "test_'$(date +%s%N)'@example.com",
        "password": "Test1234!",
        "first_name": "Test",
        "last_name": "User"
    }'
    test_case "用户注册" "POST" "/register" "$REGISTER_DATA" "" "201"

    # 获取注册响应中的用户信息
    USER_EMAIL=$(cat /tmp/response.json | jq -r '.data.email' 2>/dev/null)
    USER_ID=$(cat /tmp/response.json | jq -r '.data.id' 2>/dev/null)

    if [ -z "$USER_EMAIL" ] || [ "$USER_EMAIL" = "null" ]; then
        log_warning "无法从注册响应中提取邮箱，跳过登录测试"
        USER_EMAIL="test@example.com"
    fi

    # 用户登录
    LOGIN_DATA='{"email":"'$USER_EMAIL'","password":"Test1234!"}'
    test_case "用户登录" "POST" "/login" "$LOGIN_DATA" "" "200"

    # 提取 Token
    TOKEN=$(cat /tmp/response.json | jq -r '.data.token' 2>/dev/null)
    if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
        log_warning "无法获取 Token，部分测试将被跳过"
        TOKEN=""
    else
        log_success "成功获取 Token"
    fi

    # 检查用户名
    CHECK_USERNAME_DATA='{"username":"testuser_'$(date +%s%N)'"}'
    test_case "检查用户名可用性" "POST" "/check-username" "$CHECK_USERNAME_DATA" "" "200"

    echo -e "\n${YELLOW}--- 测试场景 2: 文章管理 ---${NC}\n"

    if [ -n "$TOKEN" ]; then
        # 创建文章
        CREATE_POST_DATA='{
            "title": "测试文章 '$(date +%s)'",
            "content": "# 测试内容\n\n这是测试文章的内容",
            "excerpt": "测试文章摘要",
            "slug": "test-post-'$(date +%s)'",
            "status": "published",
            "comment_status": "open"
        }'
        test_case "创建文章" "POST" "/posts/create" "$CREATE_POST_DATA" "$TOKEN" "201"

        # 提取文章 ID
        POST_ID=$(cat /tmp/response.json | jq -r '.data.id' 2>/dev/null)
        if [ -n "$POST_ID" ] && [ "$POST_ID" != "null" ]; then
            log_success "获取文章 ID: $POST_ID"
        else
            log_warning "无法获取文章 ID，部分测试将被跳过"
            POST_ID="1"
        fi
    else
        log_warning "未获取 Token，跳过需要认证的文章创建测试"
        POST_ID="1"
    fi

    # 获取所有文章
    test_case "获取所有文章" "GET" "/posts?page=1&limit=10" "" "" "200"

    # 获取文章详情
    test_case "获取文章详情" "GET" "/posts/$POST_ID" "" "" "200"

    # 更新文章
    if [ -n "$TOKEN" ]; then
        UPDATE_POST_DATA='{
            "title": "更新的文章标题 '$(date +%s)'",
            "content": "更新的内容"
        }'
        test_case "更新文章" "PUT" "/posts/$POST_ID" "$UPDATE_POST_DATA" "$TOKEN" "200"
    fi

    echo -e "\n${YELLOW}--- 测试场景 3: 评论管理 ---${NC}\n"

    # 获取评论列表
    test_case "获取评论列表" "GET" "/comments?post_id=$POST_ID&page=1&limit=10" "" "" "200"

    # 创建评论
    if [ -n "$TOKEN" ]; then
        CREATE_COMMENT_DATA='{
            "content": "测试评论 '$(date +%s)'",
            "post_id": '$POST_ID',
            "parent_id": null
        }'
        test_case "创建评论" "POST" "/comments" "$CREATE_COMMENT_DATA" "$TOKEN" "201"

        # 提取评论 ID
        COMMENT_ID=$(cat /tmp/response.json | jq -r '.data.id' 2>/dev/null)
        if [ -n "$COMMENT_ID" ] && [ "$COMMENT_ID" != "null" ]; then
            log_success "获取评论 ID: $COMMENT_ID"
        else
            log_warning "无法获取评论 ID"
            COMMENT_ID="1"
        fi
    else
        log_warning "未获取 Token，跳过需要认证的评论创建测试"
        COMMENT_ID="1"
    fi

    echo -e "\n${YELLOW}--- 测试场景 4: 错误处理 ---${NC}\n"

    # 无效邮箱登录
    test_case "无效邮箱登录" "POST" "/login" '{"email":"nonexistent@example.com","password":"Password123!"}' "" "401"

    # 错误密码登录
    if [ -n "$USER_EMAIL" ] && [ "$USER_EMAIL" != "null" ]; then
        test_case "错误密码登录" "POST" "/login" '{"email":"'$USER_EMAIL'","password":"WrongPassword123!"}' "" "401"
    fi

    # 未认证访问受保护资源
    test_case "未认证创建文章" "POST" "/posts/create" '{"title":"Test","content":"Test"}' "" "401"

    echo -e "\n${BLUE}================================${NC}"
    echo -e "${BLUE}  测试完成${NC}"
    echo -e "${BLUE}================================${NC}\n"

    echo "总测试数: $TOTAL"
    echo -e "${GREEN}通过: $PASS${NC}"
    echo -e "${RED}失败: $FAIL${NC}"

    if [ $FAIL -eq 0 ]; then
        echo -e "\n${GREEN}✓ 所有测试通过！${NC}\n"
        exit 0
    else
        echo -e "\n${RED}✗ 部分测试失败${NC}\n"
        exit 1
    fi
}

# 运行主函数
main "$@"
