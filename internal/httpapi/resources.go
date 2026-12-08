package httpapi

import (
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"tools.jackssybin.cn/tools/internal/resource"
)

func (s *Server) listResources(writer http.ResponseWriter, request *http.Request) {
	items, err := s.resources.Store().List(request.Context())
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"resources": items})
}

func (s *Server) createResource(writer http.ResponseWriter, request *http.Request) {
	var input resource.Input
	if err := decodeJSON(writer, request, &input, 1<<20); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "资源数据格式不正确")
		return
	}
	userID := sessionFromContext(request.Context()).User.ID
	item, err := s.resources.Store().Create(request.Context(), input, &userID, RequestID(request.Context()))
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"resource": item})
}

func (s *Server) previewShareImport(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		ShareText string `json:"shareText"`
	}
	if err := decodeJSON(writer, request, &body, 65536); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "分享内容格式不正确")
		return
	}
	draft, err := resource.ParseShareText(body.ShareText)
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_share", "未识别出受支持的网盘链接，请粘贴完整分享文本或 HTTPS 地址")
		return
	}
	categories, err := s.resources.Store().ListCategories(request.Context())
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	if len(categories) == 0 {
		writeError(writer, http.StatusConflict, "category_required", "请先新增一个分类，再使用快速新建")
		return
	}
	items, err := s.resources.Store().List(request.Context())
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	draft.Input.CategoryIDs = []int64{categories[0].ID}
	draft.Input.Slug = availableResourceSlug(draft.Input.Slug, items)
	draft.Input.Keyword = availableResourceKeyword(draft.Input.Keyword, items)
	writeJSON(writer, http.StatusOK, map[string]any{
		"input": draft.Input, "cloudDrive": draft.CloudDrive, "categoryName": categories[0].Name,
		"warnings": []string{"已默认使用公众号验证、本站一次性链接中转和上述分类。", "发布前请确认资料内容、分发权利和网盘有效性。"},
	})
}

func availableResourceSlug(base string, items []resource.Resource) string {
	base = strings.Trim(base, "-")
	for suffix := 1; ; suffix++ {
		candidate := base
		if suffix > 1 {
			candidate = base[:min(len(base), 60)] + "-" + strconv.Itoa(suffix)
		}
		if !resourceSlugExists(candidate, items) {
			return candidate
		}
	}
}

func resourceSlugExists(slug string, items []resource.Resource) bool {
	for _, item := range items {
		if strings.EqualFold(item.Slug, slug) {
			return true
		}
	}
	return false
}

func availableResourceKeyword(base string, items []resource.Resource) string {
	for suffix := 1; ; suffix++ {
		candidate := base
		if suffix > 1 {
			candidate = truncateKeyword(base, 28) + "-" + strconv.Itoa(suffix)
		}
		if !resourceKeywordExists(candidate, items) {
			return candidate
		}
	}
}

func resourceKeywordExists(keyword string, items []resource.Resource) bool {
	for _, item := range items {
		if strings.EqualFold(item.Keyword, keyword) {
			return true
		}
	}
	return false
}

func truncateKeyword(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func (s *Server) getResource(writer http.ResponseWriter, request *http.Request) {
	item, err := s.resources.Store().Get(request.Context(), pathID(request))
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"resource": item})
}

func (s *Server) updateResource(writer http.ResponseWriter, request *http.Request) {
	var input resource.Input
	if err := decodeJSON(writer, request, &input, 1<<20); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "资源数据格式不正确")
		return
	}
	userID := sessionFromContext(request.Context()).User.ID
	item, err := s.resources.Store().Update(request.Context(), pathID(request), input, &userID, RequestID(request.Context()))
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"resource": item})
}

func (s *Server) publishResource(writer http.ResponseWriter, request *http.Request) {
	s.changeResourceStatus(writer, request, "published")
}

func (s *Server) offlineResource(writer http.ResponseWriter, request *http.Request) {
	s.changeResourceStatus(writer, request, "offline")
}

func (s *Server) archiveResource(writer http.ResponseWriter, request *http.Request) {
	s.changeResourceStatus(writer, request, "archived")
}

func (s *Server) changeResourceStatus(writer http.ResponseWriter, request *http.Request, status string) {
	userID := sessionFromContext(request.Context()).User.ID
	id := pathID(request)
	if err := s.resources.ChangeStatus(request.Context(), id, status, &userID, RequestID(request.Context())); err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	item, err := s.resources.Store().Get(request.Context(), id)
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"resource": item})
}

func (s *Server) uploadResourceFile(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, resource.MaxFileSize+(1<<20))
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_upload", "上传内容过大或格式不正确")
		return
	}
	defer request.MultipartForm.RemoveAll()
	file, header, err := request.FormFile("file")
	if err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_upload", "请选择要上传的文件")
		return
	}
	defer file.Close()
	displayName := strings.TrimSpace(request.FormValue("displayName"))
	if displayName == "" {
		displayName = header.Filename
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(header.Filename)), ".")
	userID := sessionFromContext(request.Context()).User.ID
	uploaded, err := s.resources.Store().AddFile(request.Context(), pathID(request), displayName, format, file, &userID, RequestID(request.Context()))
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"file": uploaded})
}

func (s *Server) configureCloudDrive(writer http.ResponseWriter, request *http.Request) {
	var input resource.CloudDriveInput
	if err := decodeJSON(writer, request, &input, 16384); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "网盘配置格式不正确")
		return
	}
	userID := sessionFromContext(request.Context()).User.ID
	id := pathID(request)
	if err := s.resources.Store().ConfigureCloudDrive(request.Context(), id, input, &userID, RequestID(request.Context())); err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	item, err := s.resources.Store().Get(request.Context(), id)
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"resource": item})
}

type taxonomyInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (s *Server) listCategories(writer http.ResponseWriter, request *http.Request) {
	items, err := s.resources.Store().ListCategories(request.Context())
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"categories": items})
}

func (s *Server) createCategory(writer http.ResponseWriter, request *http.Request) {
	s.createTaxonomy(writer, request, true)
}

func (s *Server) listTags(writer http.ResponseWriter, request *http.Request) {
	items, err := s.resources.Store().ListTags(request.Context())
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"tags": items})
}

func (s *Server) createTag(writer http.ResponseWriter, request *http.Request) {
	s.createTaxonomy(writer, request, false)
}

func (s *Server) createTaxonomy(writer http.ResponseWriter, request *http.Request, category bool) {
	var input taxonomyInput
	if err := decodeJSON(writer, request, &input, 4096); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid_request", "分类或标签格式不正确")
		return
	}
	var item resource.Taxonomy
	var err error
	if category {
		item, err = s.resources.Store().CreateCategory(request.Context(), input.Name, input.Slug)
	} else {
		item, err = s.resources.Store().CreateTag(request.Context(), input.Name, input.Slug)
	}
	if err != nil {
		s.writeResourceError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"taxonomy": item})
}

func (s *Server) requireResourceAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		role := sessionFromContext(request.Context()).User.Role
		if role != "admin" && role != "editor" {
			writeError(writer, http.StatusForbidden, "forbidden", "没有执行此操作的权限")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func (s *Server) writeResourceError(writer http.ResponseWriter, request *http.Request, err error) {
	switch {
	case errors.Is(err, resource.ErrNotFound):
		writeError(writer, http.StatusNotFound, "not_found", "资源不存在")
	case errors.Is(err, resource.ErrPublishValidation):
		writeError(writer, http.StatusUnprocessableEntity, "publish_validation", "发布前请补全详情、封面、来源、许可、分类和至少一种交付方式")
	case errors.Is(err, resource.ErrInvalidTaxonomy):
		writeError(writer, http.StatusBadRequest, "invalid_taxonomy", "分类或标签名称、标识不正确")
	default:
		s.logger.Error("resource request failed", "requestId", RequestID(request.Context()), "error", err)
		writeError(writer, http.StatusBadRequest, "resource_error", "操作失败，请检查输入、口令是否重复以及静态发布状态")
	}
}

func pathID(request *http.Request) int64 {
	id, _ := strconv.ParseInt(request.PathValue("id"), 10, 64)
	return id
}
