package post

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/testhelper"
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type PostLogicTestSuite struct {
	suite.Suite
	svcCtx *svc.ServiceContext
	ctx    context.Context
}

func (suite *PostLogicTestSuite) SetupTest() {
	testhelper.SetupTestDB()
	suite.svcCtx = &svc.ServiceContext{
		DB: testhelper.TestDB,
	}
	suite.ctx = context.Background()

	testhelper.ClearTable(&model.Post{})
	testhelper.ClearTable(&model.Category{})
	testhelper.ClearTable(&model.User{})
}

func (suite *PostLogicTestSuite) TearDownTest() {
	testhelper.ClearTable(&model.Post{})
	testhelper.ClearTable(&model.Category{})
	testhelper.ClearTable(&model.User{})
}

func TestPostLogicTestSuite(t *testing.T) {
	suite.Run(t, new(PostLogicTestSuite))
}

func (suite *PostLogicTestSuite) TestCreatePost_Success() {
	user := testhelper.CreateTestUser()
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewCreatePostLogic(suite.ctx, suite.svcCtx)

	req := &model.PostCreateReq{
		CategoryID: category.ID,
		Title:      "测试帖子",
		Content:    "这是测试内容",
		Status:     "published",
	}

	resp, err := logic.CreatePost(strconv.FormatInt(user.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	data, ok := resp.Data.(map[string]interface{})
	assert.True(suite.T(), ok)
	assert.NotZero(suite.T(), data["post_id"])

	var post model.Post
	testhelper.TestDB.First(&post, data["post_id"])
	assert.Equal(suite.T(), "测试帖子", post.Title)
	assert.Equal(suite.T(), category.ID, post.CategoryID)
}

func (suite *PostLogicTestSuite) TestCreatePost_InvalidCategory() {
	user := testhelper.CreateTestUser()

	logic := NewCreatePostLogic(suite.ctx, suite.svcCtx)

	req := &model.PostCreateReq{
		CategoryID: 999999,
		Title:      "测试帖子",
		Content:    "测试内容",
	}

	resp, err := logic.CreatePost(strconv.FormatInt(user.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusNotFound, resp.Code)
}

func (suite *PostLogicTestSuite) TestCreatePost_UpdateCategoryPostCount() {
	user := testhelper.CreateTestUser()
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewCreatePostLogic(suite.ctx, suite.svcCtx)

	req := &model.PostCreateReq{
		CategoryID: category.ID,
		Title:      "测试帖子1",
		Content:    "测试内容",
	}

	resp, err := logic.CreatePost(strconv.FormatInt(user.ID, 10), req)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	req2 := &model.PostCreateReq{
		CategoryID: category.ID,
		Title:      "测试帖子2",
		Content:    "测试内容",
	}

	resp, err = logic.CreatePost(strconv.FormatInt(user.ID, 10), req2)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updatedCategory model.Category
	testhelper.TestDB.First(&updatedCategory, category.ID)
	assert.Equal(suite.T(), 2, updatedCategory.PostCount)
}

func (suite *PostLogicTestSuite) TestGetPostList_WithCategoryFilter() {
	user := testhelper.CreateTestUser()
	cat1 := testhelper.CreateTestCategory("开发专区", "development", 0)
	cat2 := testhelper.CreateTestCategory("闲聊灌水", "chat", 0)

	testhelper.CreateTestPost(user.ID, cat1.ID, "开发帖子1", "内容")
	testhelper.CreateTestPost(user.ID, cat1.ID, "开发帖子2", "内容")
	testhelper.CreateTestPost(user.ID, cat2.ID, "闲聊帖子", "内容")

	logic := NewGetPostListLogic(suite.ctx, suite.svcCtx)

	req := &model.PageReq{
		Page:     1,
		PageSize: 10,
	}

	resp, err := logic.GetPostList(req, "", "", strconv.FormatInt(cat1.ID, 10), "created")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	pageResp := resp.Data.(*model.PageResp)
	assert.Equal(suite.T(), int64(2), pageResp.Total)
}

func (suite *PostLogicTestSuite) TestGetPostList_WithChildCategoryFilter() {
	user := testhelper.CreateTestUser()
	parentCat := testhelper.CreateTestCategory("开发专区", "development", 0)
	childCat1 := testhelper.CreateTestCategory("Go开发", "go", parentCat.ID)
	childCat2 := testhelper.CreateTestCategory("Python开发", "python", parentCat.ID)

	testhelper.CreateTestPost(user.ID, childCat1.ID, "Go帖子", "内容")
	testhelper.CreateTestPost(user.ID, childCat2.ID, "Python帖子", "内容")
	testhelper.CreateTestPost(user.ID, 0, "无分类帖子", "内容")

	logic := NewGetPostListLogic(suite.ctx, suite.svcCtx)

	req := &model.PageReq{
		Page:     1,
		PageSize: 10,
	}

	resp, err := logic.GetPostList(req, "", "", strconv.FormatInt(parentCat.ID, 10), "created")

	assert.NoError(suite.T(), err)

	pageResp := resp.Data.(*model.PageResp)
	assert.Equal(suite.T(), int64(2), pageResp.Total)
}

func (suite *PostLogicTestSuite) TestGetPostList_TopPostsFirst() {
	user := testhelper.CreateTestUser()

	post1 := testhelper.CreateTestPost(user.ID, 0, "普通帖子1", "内容")
	post2 := testhelper.CreateTestPost(user.ID, 0, "置顶帖子", "内容")
	testhelper.TestDB.Model(post2).Update("is_top", true)
	post3 := testhelper.CreateTestPost(user.ID, 0, "普通帖子2", "内容")

	logic := NewGetPostListLogic(suite.ctx, suite.svcCtx)

	req := &model.PageReq{
		Page:     1,
		PageSize: 10,
	}

	resp, err := logic.GetPostList(req, "", "", "", "created")

	assert.NoError(suite.T(), err)

	pageResp := resp.Data.(*model.PageResp)
	list := pageResp.List.([]*model.PostListResp)

	assert.True(suite.T(), list[0].IsTop)
	assert.Equal(suite.T(), "置顶帖子", list[0].Title)
}

func (suite *PostLogicTestSuite) TestGetPostList_SortByLastComment() {
	user := testhelper.CreateTestUser()

	now := time.Now()
	earlier := now.Add(-10 * time.Hour)
	later := now.Add(-5 * time.Hour)

	post1 := testhelper.CreateTestPost(user.ID, 0, "较早回复帖子", "内容")
	testhelper.TestDB.Model(post1).Update("last_commented_at", earlier)

	post2 := testhelper.CreateTestPost(user.ID, 0, "较晚回复帖子", "内容")
	testhelper.TestDB.Model(post2).Update("last_commented_at", later)

	logic := NewGetPostListLogic(suite.ctx, suite.svcCtx)

	req := &model.PageReq{
		Page:     1,
		PageSize: 10,
	}

	resp, err := logic.GetPostList(req, "", "", "", "last_comment")

	assert.NoError(suite.T(), err)

	pageResp := resp.Data.(*model.PageResp)
	list := pageResp.List.([]*model.PostListResp)

	assert.Equal(suite.T(), "较晚回复帖子", list[0].Title)
}

func (suite *PostLogicTestSuite) TestGetPostList_SortByOldest() {
	user := testhelper.CreateTestUser()

	post1 := testhelper.CreateTestPost(user.ID, 0, "较早发布帖子", "内容")
	testhelper.TestDB.Model(post1).Update("created_at", time.Now().Add(-10*time.Hour))

	post2 := testhelper.CreateTestPost(user.ID, 0, "较晚发布帖子", "内容")
	testhelper.TestDB.Model(post2).Update("created_at", time.Now().Add(-1*time.Hour))

	logic := NewGetPostListLogic(suite.ctx, suite.svcCtx)

	req := &model.PageReq{
		Page:     1,
		PageSize: 10,
	}

	resp, err := logic.GetPostList(req, "", "", "", "oldest")

	assert.NoError(suite.T(), err)

	pageResp := resp.Data.(*model.PageResp)
	list := pageResp.List.([]*model.PostListResp)

	assert.Equal(suite.T(), "较早发布帖子", list[0].Title)
}

func (suite *PostLogicTestSuite) TestGetPostDetail_WithCategoryInfo() {
	user := testhelper.CreateTestUser()
	category := testhelper.CreateTestCategory("开发专区", "development", 0)
	post := testhelper.CreateTestPost(user.ID, category.ID, "测试帖子", "测试内容")

	logic := NewGetPostDetailLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetPostDetail(strconv.FormatInt(post.ID, 10), "")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	detail := resp.Data.(*model.PostDetailResp)
	assert.NotNil(suite.T(), detail.Category)
	assert.Equal(suite.T(), category.ID, detail.Category.ID)
	assert.Equal(suite.T(), "开发专区", detail.Category.Name)
}

func (suite *PostLogicTestSuite) TestTogglePostTop_Success() {
	user := testhelper.CreateTestAdmin()
	post := testhelper.CreateTestPost(user.ID, 0, "测试帖子", "内容")

	logic := NewTogglePostTopLogic(suite.ctx, suite.svcCtx)

	req := &model.PostTopReq{
		PostID: post.ID,
		IsTop:  true,
	}

	resp, err := logic.TogglePostTop(req, "admin")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updatedPost model.Post
	testhelper.TestDB.First(&updatedPost, post.ID)
	assert.True(suite.T(), updatedPost.IsTop)
}

func (suite *PostLogicTestSuite) TestTogglePostTop_Untoggle() {
	user := testhelper.CreateTestAdmin()
	post := testhelper.CreateTestPost(user.ID, 0, "测试帖子", "内容")
	testhelper.TestDB.Model(post).Update("is_top", true)

	logic := NewTogglePostTopLogic(suite.ctx, suite.svcCtx)

	req := &model.PostTopReq{
		PostID: post.ID,
		IsTop:  false,
	}

	resp, err := logic.TogglePostTop(req, "admin")

	assert.NoError(suite.T(), err)

	var updatedPost model.Post
	testhelper.TestDB.First(&updatedPost, post.ID)
	assert.False(suite.T(), updatedPost.IsTop)
}

func (suite *PostLogicTestSuite) TestTogglePostTop_OnlyAdmin() {
	user := testhelper.CreateTestUser()
	post := testhelper.CreateTestPost(user.ID, 0, "测试帖子", "内容")

	logic := NewTogglePostTopLogic(suite.ctx, suite.svcCtx)

	req := &model.PostTopReq{
		PostID: post.ID,
		IsTop:  true,
	}

	resp, err := logic.TogglePostTop(req, "user")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusForbidden, resp.Code)
}

func (suite *PostLogicTestSuite) TestTogglePostTop_PostNotFound() {
	logic := NewTogglePostTopLogic(suite.ctx, suite.svcCtx)

	req := &model.PostTopReq{
		PostID: 999999,
		IsTop:  true,
	}

	resp, err := logic.TogglePostTop(req, "admin")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusNotFound, resp.Code)
}

func (suite *PostLogicTestSuite) TestUpdatePost_ChangeCategory() {
	user := testhelper.CreateTestUser()
	cat1 := testhelper.CreateTestCategory("分类1", "cat1", 0)
	cat2 := testhelper.CreateTestCategory("分类2", "cat2", 0)

	post := testhelper.CreateTestPost(user.ID, cat1.ID, "测试帖子", "内容")

	testhelper.TestDB.Model(&model.Category{}).Where("id = ?", cat1.ID).Update("post_count", 1)

	logic := NewUpdatePostLogic(suite.ctx, suite.svcCtx)

	req := &model.PostUpdateReq{
		CategoryID: cat2.ID,
	}

	resp, err := logic.UpdatePost(strconv.FormatInt(post.ID, 10), strconv.FormatInt(user.ID, 10), "user", req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updatedCat1 model.Category
	var updatedCat2 model.Category
	testhelper.TestDB.First(&updatedCat1, cat1.ID)
	testhelper.TestDB.First(&updatedCat2, cat2.ID)

	assert.Equal(suite.T(), 0, updatedCat1.PostCount)
	assert.Equal(suite.T(), 1, updatedCat2.PostCount)
}

func (suite *PostLogicTestSuite) TestDeletePost_UpdateCategoryPostCount() {
	user := testhelper.CreateTestUser()
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	post1 := testhelper.CreateTestPost(user.ID, category.ID, "测试帖子1", "内容")
	post2 := testhelper.CreateTestPost(user.ID, category.ID, "测试帖子2", "内容")

	testhelper.TestDB.Model(&model.Category{}).Where("id = ?", category.ID).Update("post_count", 2)

	logic := NewDeletePostLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.DeletePost(strconv.FormatInt(post1.ID, 10), strconv.FormatInt(user.ID, 10), "user")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updatedCategory model.Category
	testhelper.TestDB.First(&updatedCategory, category.ID)
	assert.Equal(suite.T(), 1, updatedCategory.PostCount)

	var deletedPost model.Post
	testhelper.TestDB.First(&deletedPost, post1.ID)
	assert.Equal(suite.T(), "deleted", deletedPost.Status)
}
