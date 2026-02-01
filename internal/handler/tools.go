package handler

import (
	"DevOpsKit/internal/dto"
	"DevOpsKit/internal/service"
	"DevOpsKit/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// ToolsHandler 工具箱 HTTP 接口（IP 归属、DNS 解析）
type ToolsHandler struct {
	svc *service.ToolsService
}

// NewToolsHandler 创建工具箱处理器
func NewToolsHandler(svc *service.ToolsService) *ToolsHandler {
	return &ToolsHandler{svc: svc}
}

// IpInfo godoc
// @Summary      IP 归属查询
// @Description  代理 ip-api.com 单条接口，返回 IP 归属地、ISP、AS 等信息
// @Tags         tools
// @Accept       json
// @Produce      json
// @Param        body  body  dto.IpInfoRequest  true  "请求体：ip"
// @Success      200  {object}  response.IpInfoResult
// @Failure      400  {object}  response.ErrorBody
// @Failure      500  {object}  response.ErrorBody
// @Router       /v1/tools/ip-info [post]
func (h *ToolsHandler) IpInfo(c *fiber.Ctx) error {
	var req dto.IpInfoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.IpInfo(&req)
	if err != nil {
		if ae, ok := service.AsAggregateError(err); ok {
			return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
				Error: response.ErrDetail{Code: ae.Code(), Message: ae.Error()},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInternalError, Message: "Internal server error"},
		})
	}
	return c.JSON(res)
}

// DNS godoc
// @Summary      域名解析
// @Description  使用 Go net 包解析域名：A/AAAA、CNAME、MX、TXT
// @Tags         tools
// @Accept       json
// @Produce      json
// @Param        body  body  dto.DnsRequest  true  "请求体：domain"
// @Success      200  {object}  response.DnsResult
// @Failure      400  {object}  response.ErrorBody
// @Failure      500  {object}  response.ErrorBody
// @Router       /v1/tools/dns [post]
func (h *ToolsHandler) DNS(c *fiber.Ctx) error {
	var req dto.DnsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidDomain, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.DNS(&req)
	if err != nil {
		if ae, ok := service.AsAggregateError(err); ok {
			return c.Status(fiber.StatusBadRequest).JSON(ae.ResponseBody())
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInternalError, Message: "Internal server error"},
		})
	}
	return c.JSON(res)
}
