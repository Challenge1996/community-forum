package category

import (
	"community-forum/internal/model"
	"community-forum/internal/svc"
	"context"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type CreateCategoryLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewCreateCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCategoryLogic {
	return &CreateCategoryLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *CreateCategoryLogic) CreateCategory(req *model.CategoryCreateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	if req.ParentID > 0 {
		var parent model.Category
		if err := l.svcCtx.DB.First(&parent, req.ParentID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "父分类不存在"), nil
			}
			l.Logger.Errorf("查询父分类失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
	}

	var existing model.Category
	if err := l.svcCtx.DB.Where("slug = ?", req.Slug).First(&existing).Error; err == nil {
		return model.ErrorResponse(model.StatusBadRequest, "分类标识已存在"), nil
	}

	category := &model.Category{
		ParentID:    req.ParentID,
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Icon:        req.Icon,
		Sort:        req.Sort,
		Status:      "active",
	}

	if err := l.svcCtx.DB.Create(category).Error; err != nil {
		l.Logger.Errorf("创建分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "创建分类失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"category_id": category.ID,
		"message":     "创建成功",
	}), nil
}

type GetCategoryListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCategoryListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCategoryListLogic {
	return &GetCategoryListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCategoryListLogic) GetCategoryList(onlyActive bool) (*model.Response, error) {
	var categories []model.Category
	query := l.svcCtx.DB.Order("sort ASC, id ASC")

	if onlyActive {
		query = query.Where("status = ?", "active")
	}

	if err := query.Find(&categories).Error; err != nil {
		l.Logger.Errorf("查询分类列表失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	var categoryList []*model.CategoryDetailResp
	for _, cat := range categories {
		categoryList = append(categoryList, &model.CategoryDetailResp{
			ID:          cat.ID,
			ParentID:    cat.ParentID,
			Name:        cat.Name,
			Slug:        cat.Slug,
			Description: cat.Description,
			Icon:        cat.Icon,
			Sort:        cat.Sort,
			Status:      cat.Status,
			PostCount:   cat.PostCount,
			CreatedAt:   cat.CreatedAt,
			UpdatedAt:   cat.UpdatedAt,
		})
	}

	return model.SuccessResponse(categoryList), nil
}

type GetCategoryTreeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCategoryTreeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCategoryTreeLogic {
	return &GetCategoryTreeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCategoryTreeLogic) GetCategoryTree() (*model.Response, error) {
	var categories []model.Category
	if err := l.svcCtx.DB.Where("status = ?", "active").Order("sort ASC, id ASC").Find(&categories).Error; err != nil {
		l.Logger.Errorf("查询分类树失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "查询失败"), err
	}

	categoryMap := make(map[int64]*model.CategoryTreeResp)
	var rootCategories []*model.CategoryTreeResp

	for _, cat := range categories {
		categoryMap[cat.ID] = &model.CategoryTreeResp{
			ID:          cat.ID,
			ParentID:    cat.ParentID,
			Name:        cat.Name,
			Slug:        cat.Slug,
			Description: cat.Description,
			Icon:        cat.Icon,
			Sort:        cat.Sort,
			PostCount:   cat.PostCount,
			Children:    []model.CategoryTreeResp{},
		}
	}

	for _, cat := range categories {
		node := categoryMap[cat.ID]
		if cat.ParentID == 0 {
			rootCategories = append(rootCategories, node)
		} else {
			if parent, exists := categoryMap[cat.ParentID]; exists {
				parent.Children = append(parent.Children, *node)
			}
		}
	}

	return model.SuccessResponse(rootCategories), nil
}

type GetCategoryDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCategoryDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCategoryDetailLogic {
	return &GetCategoryDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCategoryDetailLogic) GetCategoryDetail(categoryIDStr string) (*model.Response, error) {
	categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的分类ID"), nil
	}

	var category model.Category
	if err := l.svcCtx.DB.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "分类不存在"), nil
		}
		l.Logger.Errorf("查询分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	resp := &model.CategoryDetailResp{
		ID:          category.ID,
		ParentID:    category.ParentID,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
		Icon:        category.Icon,
		Sort:        category.Sort,
		Status:      category.Status,
		PostCount:   category.PostCount,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}

	if category.ParentID > 0 {
		var parent model.Category
		if err := l.svcCtx.DB.First(&parent, category.ParentID).Error; err == nil {
			resp.Parent = &model.CategoryDetailResp{
				ID:          parent.ID,
				ParentID:    parent.ParentID,
				Name:        parent.Name,
				Slug:        parent.Slug,
				Description: parent.Description,
				Icon:        parent.Icon,
				Sort:        parent.Sort,
				Status:      parent.Status,
				PostCount:   parent.PostCount,
				CreatedAt:   parent.CreatedAt,
				UpdatedAt:   parent.UpdatedAt,
			}
		}
	}

	var children []model.Category
	if err := l.svcCtx.DB.Where("parent_id = ?", category.ID).Order("sort ASC, id ASC").Find(&children).Error; err == nil {
		for _, child := range children {
			resp.Children = append(resp.Children, model.CategoryDetailResp{
				ID:          child.ID,
				ParentID:    child.ParentID,
				Name:        child.Name,
				Slug:        child.Slug,
				Description: child.Description,
				Icon:        child.Icon,
				Sort:        child.Sort,
				Status:      child.Status,
				PostCount:   child.PostCount,
				CreatedAt:   child.CreatedAt,
				UpdatedAt:   child.UpdatedAt,
			})
		}
	}

	return model.SuccessResponse(resp), nil
}

type UpdateCategoryLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	validate *validator.Validate
}

func NewUpdateCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCategoryLogic {
	return &UpdateCategoryLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		validate: validator.New(),
	}
}

func (l *UpdateCategoryLogic) UpdateCategory(categoryIDStr string, req *model.CategoryUpdateReq) (*model.Response, error) {
	if err := l.validate.Struct(req); err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "参数验证失败: "+err.Error()), nil
	}

	categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的分类ID"), nil
	}

	var category model.Category
	if err := l.svcCtx.DB.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "分类不存在"), nil
		}
		l.Logger.Errorf("查询分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	if req.ParentID > 0 && req.ParentID != category.ParentID {
		if req.ParentID == category.ID {
			return model.ErrorResponse(model.StatusBadRequest, "不能将自己设为父分类"), nil
		}

		var childIDs []int64
		l.getChildIDs(category.ID, &childIDs)
		for _, childID := range childIDs {
			if childID == req.ParentID {
				return model.ErrorResponse(model.StatusBadRequest, "不能将子分类设为父分类"), nil
			}
		}

		var parent model.Category
		if err := l.svcCtx.DB.First(&parent, req.ParentID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return model.ErrorResponse(model.StatusNotFound, "父分类不存在"), nil
			}
			l.Logger.Errorf("查询父分类失败: %v", err)
			return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
		}
	}

	if req.Slug != "" && req.Slug != category.Slug {
		var existing model.Category
		if err := l.svcCtx.DB.Where("slug = ? AND id != ?", req.Slug, categoryID).First(&existing).Error; err == nil {
			return model.ErrorResponse(model.StatusBadRequest, "分类标识已存在"), nil
		}
	}

	updates := make(map[string]interface{})
	if req.ParentID >= 0 {
		updates["parent_id"] = req.ParentID
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Slug != "" {
		updates["slug"] = req.Slug
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}
	if req.Sort >= 0 {
		updates["sort"] = req.Sort
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if len(updates) == 0 {
		return model.ErrorResponse(model.StatusBadRequest, "没有需要更新的字段"), nil
	}

	if err := l.svcCtx.DB.Model(&category).Updates(updates).Error; err != nil {
		l.Logger.Errorf("更新分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "更新失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": "更新成功",
	}), nil
}

func (l *UpdateCategoryLogic) getChildIDs(parentID int64, childIDs *[]int64) {
	var children []model.Category
	if err := l.svcCtx.DB.Where("parent_id = ?", parentID).Find(&children).Error; err != nil {
		return
	}
	for _, child := range children {
		*childIDs = append(*childIDs, child.ID)
		l.getChildIDs(child.ID, childIDs)
	}
}

type DeleteCategoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCategoryLogic {
	return &DeleteCategoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCategoryLogic) DeleteCategory(categoryIDStr string) (*model.Response, error) {
	categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
	if err != nil {
		return model.ErrorResponse(model.StatusBadRequest, "无效的分类ID"), nil
	}

	var category model.Category
	if err := l.svcCtx.DB.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.ErrorResponse(model.StatusNotFound, "分类不存在"), nil
		}
		l.Logger.Errorf("查询分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "服务器内部错误"), err
	}

	var childCount int64
	l.svcCtx.DB.Model(&model.Category{}).Where("parent_id = ?", categoryID).Count(&childCount)
	if childCount > 0 {
		return model.ErrorResponse(model.StatusBadRequest, "该分类下有子分类，无法删除"), nil
	}

	var postCount int64
	l.svcCtx.DB.Model(&model.Post{}).Where("category_id = ? AND status != ?", categoryID, "deleted").Count(&postCount)
	if postCount > 0 {
		return model.ErrorResponse(model.StatusBadRequest, "该分类下有帖子，无法删除"), nil
	}

	if err := l.svcCtx.DB.Delete(&category).Error; err != nil {
		l.Logger.Errorf("删除分类失败: %v", err)
		return model.ErrorResponse(model.StatusInternalError, "删除失败"), err
	}

	return model.SuccessResponse(map[string]interface{}{
		"message": "删除成功",
	}), nil
}
