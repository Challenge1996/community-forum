package category

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"community-forum/internal/testhelper"
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type CategoryLogicTestSuite struct {
	suite.Suite
	svcCtx *svc.ServiceContext
	ctx    context.Context
}

func (suite *CategoryLogicTestSuite) SetupTest() {
	testhelper.SetupTestDB()
	suite.svcCtx = &svc.ServiceContext{
		DB: testhelper.TestDB,
	}
	suite.ctx = context.Background()

	testhelper.ClearTable(&model.Category{})
}

func (suite *CategoryLogicTestSuite) TearDownTest() {
	testhelper.ClearTable(&model.Category{})
}

func TestCategoryLogicTestSuite(t *testing.T) {
	suite.Run(t, new(CategoryLogicTestSuite))
}

func (suite *CategoryLogicTestSuite) TestCreateCategory_Success() {
	logic := NewCreateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryCreateReq{
		ParentID:    0,
		Name:        "开发专区",
		Slug:        "development",
		Description: "技术开发相关讨论",
		Sort:        1,
	}

	resp, err := logic.CreateCategory(req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)
	assert.Equal(suite.T(), "success", resp.Message)

	data, ok := resp.Data.(map[string]interface{})
	assert.True(suite.T(), ok)
	assert.NotZero(suite.T(), data["category_id"])

	var category model.Category
	testhelper.TestDB.First(&category, data["category_id"])
	assert.Equal(suite.T(), "开发专区", category.Name)
	assert.Equal(suite.T(), "development", category.Slug)
}

func (suite *CategoryLogicTestSuite) TestCreateCategory_InvalidParams() {
	logic := NewCreateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryCreateReq{
		ParentID: 0,
		Name:     "",
		Slug:     "",
	}

	resp, err := logic.CreateCategory(req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestCreateCategory_DuplicateSlug() {
	testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewCreateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryCreateReq{
		ParentID: 0,
		Name:     "另一个开发专区",
		Slug:     "development",
	}

	resp, err := logic.CreateCategory(req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
	assert.Contains(suite.T(), resp.Message, "已存在")
}

func (suite *CategoryLogicTestSuite) TestCreateCategory_ChildCategory() {
	parent := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewCreateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryCreateReq{
		ParentID:    parent.ID,
		Name:        "Go开发",
		Slug:        "go-development",
		Description: "Go语言开发讨论",
	}

	resp, err := logic.CreateCategory(req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var category model.Category
	data := resp.Data.(map[string]interface{})
	testhelper.TestDB.First(&category, data["category_id"])
	assert.Equal(suite.T(), parent.ID, category.ParentID)
}

func (suite *CategoryLogicTestSuite) TestGetCategoryList_AllCategories() {
	testhelper.CreateTestCategory("开发专区", "development", 0)
	testhelper.CreateTestCategory("技术交流", "technical", 0)

	logic := NewGetCategoryListLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryList(false)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	categories, ok := resp.Data.([]*model.CategoryDetailResp)
	assert.True(suite.T(), ok)
	assert.GreaterOrEqual(suite.T(), len(categories), 2)
}

func (suite *CategoryLogicTestSuite) TestGetCategoryList_OnlyActive() {
	testhelper.CreateTestCategory("开发专区", "development", 0)
	inactive := testhelper.CreateTestCategory("已禁用", "inactive", 0)
	testhelper.TestDB.Model(inactive).Update("status", "inactive")

	logic := NewGetCategoryListLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryList(true)

	assert.NoError(suite.T(), err)

	categories := resp.Data.([]*model.CategoryDetailResp)
	for _, cat := range categories {
		assert.Equal(suite.T(), "active", cat.Status)
	}
}

func (suite *CategoryLogicTestSuite) TestGetCategoryTree_TreeStructure() {
	parent1 := testhelper.CreateTestCategory("开发专区", "development", 0)
	parent2 := testhelper.CreateTestCategory("技术交流", "technical", 0)
	testhelper.CreateTestCategory("Go开发", "go", parent1.ID)
	testhelper.CreateTestCategory("Python开发", "python", parent1.ID)
	testhelper.CreateTestCategory("前端技术", "frontend", parent2.ID)

	logic := NewGetCategoryTreeLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryTree()

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	roots, ok := resp.Data.([]*model.CategoryTreeResp)
	assert.True(suite.T(), ok)
	assert.Equal(suite.T(), 2, len(roots))

	for _, root := range roots {
		if root.Slug == "development" {
			assert.Equal(suite.T(), 2, len(root.Children))
		}
		if root.Slug == "technical" {
			assert.Equal(suite.T(), 1, len(root.Children))
		}
	}
}

func (suite *CategoryLogicTestSuite) TestGetCategoryDetail_Success() {
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewGetCategoryDetailLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryDetail(strconv.FormatInt(category.ID, 10))

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	detail, ok := resp.Data.(*model.CategoryDetailResp)
	assert.True(suite.T(), ok)
	assert.Equal(suite.T(), category.ID, detail.ID)
	assert.Equal(suite.T(), "开发专区", detail.Name)
}

func (suite *CategoryLogicTestSuite) TestGetCategoryDetail_WithChildren() {
	parent := testhelper.CreateTestCategory("开发专区", "development", 0)
	testhelper.CreateTestCategory("Go开发", "go", parent.ID)
	testhelper.CreateTestCategory("Python开发", "python", parent.ID)

	logic := NewGetCategoryDetailLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryDetail(strconv.FormatInt(parent.ID, 10))

	assert.NoError(suite.T(), err)

	detail := resp.Data.(*model.CategoryDetailResp)
	assert.Equal(suite.T(), 2, len(detail.Children))
}

func (suite *CategoryLogicTestSuite) TestGetCategoryDetail_NotFound() {
	logic := NewGetCategoryDetailLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryDetail("999999")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusNotFound, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestGetCategoryDetail_InvalidID() {
	logic := NewGetCategoryDetailLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.GetCategoryDetail("invalid-id")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestUpdateCategory_Success() {
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewUpdateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryUpdateReq{
		Name:        "新开发专区",
		Description: "新的描述",
	}

	resp, err := logic.UpdateCategory(strconv.FormatInt(category.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updated model.Category
	testhelper.TestDB.First(&updated, category.ID)
	assert.Equal(suite.T(), "新开发专区", updated.Name)
	assert.Equal(suite.T(), "新的描述", updated.Description)
}

func (suite *CategoryLogicTestSuite) TestUpdateCategory_ChangeParent() {
	oldParent := testhelper.CreateTestCategory("旧父分类", "old-parent", 0)
	newParent := testhelper.CreateTestCategory("新父分类", "new-parent", 0)
	category := testhelper.CreateTestCategory("子分类", "child", oldParent.ID)

	logic := NewUpdateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryUpdateReq{
		ParentID: newParent.ID,
	}

	resp, err := logic.UpdateCategory(strconv.FormatInt(category.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var updated model.Category
	testhelper.TestDB.First(&updated, category.ID)
	assert.Equal(suite.T(), newParent.ID, updated.ParentID)
}

func (suite *CategoryLogicTestSuite) TestUpdateCategory_CannotSetSelfAsParent() {
	category := testhelper.CreateTestCategory("开发专区", "development", 0)

	logic := NewUpdateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryUpdateReq{
		ParentID: category.ID,
	}

	resp, err := logic.UpdateCategory(strconv.FormatInt(category.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestUpdateCategory_CannotSetChildAsParent() {
	parent := testhelper.CreateTestCategory("父分类", "parent", 0)
	child := testhelper.CreateTestCategory("子分类", "child", parent.ID)

	logic := NewUpdateCategoryLogic(suite.ctx, suite.svcCtx)

	req := &model.CategoryUpdateReq{
		ParentID: child.ID,
	}

	resp, err := logic.UpdateCategory(strconv.FormatInt(parent.ID, 10), req)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestDeleteCategory_Success() {
	category := testhelper.CreateTestCategory("待删除分类", "to-delete", 0)

	logic := NewDeleteCategoryLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.DeleteCategory(strconv.FormatInt(category.ID, 10))

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusSuccess, resp.Code)

	var count int64
	testhelper.TestDB.Model(&model.Category{}).Where("id = ?", category.ID).Count(&count)
	assert.Equal(suite.T(), int64(0), count)
}

func (suite *CategoryLogicTestSuite) TestDeleteCategory_WithChildren() {
	parent := testhelper.CreateTestCategory("父分类", "parent", 0)
	testhelper.CreateTestCategory("子分类", "child", parent.ID)

	logic := NewDeleteCategoryLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.DeleteCategory(strconv.FormatInt(parent.ID, 10))

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestDeleteCategory_WithPosts() {
	category := testhelper.CreateTestCategory("有帖子的分类", "with-posts", 0)
	user := testhelper.CreateTestUser()
	testhelper.CreateTestPost(user.ID, category.ID, "测试帖子", "测试内容")

	logic := NewDeleteCategoryLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.DeleteCategory(strconv.FormatInt(category.ID, 10))

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusBadRequest, resp.Code)
}

func (suite *CategoryLogicTestSuite) TestDeleteCategory_NotFound() {
	logic := NewDeleteCategoryLogic(suite.ctx, suite.svcCtx)

	resp, err := logic.DeleteCategory("999999")

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), model.StatusNotFound, resp.Code)
}
