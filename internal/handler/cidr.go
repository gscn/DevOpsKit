package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"DevOpsKit/internal/dto"
	"DevOpsKit/internal/service"
	"DevOpsKit/pkg/response"
)

// formatAsText 将字符串列表转为纯文本（每行一个）
func formatAsText(items []string) string {
	return strings.Join(items, "\n")
}

// formatAsCSV 将字符串列表转为 CSV（带表头）
func formatAsCSV(items []string, header string) string {
	var b strings.Builder
	b.WriteString(header + "\n")
	for _, item := range items {
		b.WriteString(item + "\n")
	}
	return b.String()
}

// CIDRHandler HTTP 接口层
type CIDRHandler struct {
	svc *service.CIDRService
}

// NewCIDRHandler 创建 CIDR 处理器
func NewCIDRHandler(svc *service.CIDRService) *CIDRHandler {
	return &CIDRHandler{svc: svc}
}

// Aggregate godoc
// @Summary      IP 批量合并为最小 CIDR
// @Description  将批量 IPv4 地址合并为最小 CIDR 网段集合，用于防火墙、WAF、封禁策略。支持 ips 数组或 raw 多行/逗号/空格分隔文本，自动去重、排序；不扩大封禁范围。可选 options.output_formats 返回 iptables/nginx/cloudflare 格式。支持 ?format=text 或 format=csv 导出纯文本/CSV。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.AggregateRequest  true  "请求体：ips 或 raw 至少其一"
// @Param        format  query  string  false  "导出格式：text 或 csv（默认 JSON）"
// @Success      200  {object}  response.AggregateSuccess  "成功返回 CIDR 列表及统计"
// @Failure      400  {object}  response.ErrorBody  "EMPTY_IP_LIST / TOO_MANY_IPS / INVALID_IP_INPUT"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/aggregate [post]
func (h *CIDRHandler) Aggregate(c *fiber.Ctx) error {
	var req dto.AggregateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}

	res, err := h.svc.Aggregate(&req)
	if err != nil {
		if ae, ok := service.AsAggregateError(err); ok {
			status := fiber.StatusBadRequest
			if ae.Code() == response.CodeTooManyIPs {
				status = fiber.StatusBadRequest
			}
			return c.Status(status).JSON(response.ErrorBody{
				Error: response.ErrDetail{Code: ae.Code(), Message: ae.Error()},
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInternalError, Message: "Internal server error"},
		})
	}

	// 支持 ?format=text 或 format=csv
	format := c.Query("format")
	if format == "text" {
		return c.Type("text/plain").SendString(formatAsText(res.CIDRs))
	}
	if format == "csv" {
		return c.Type("text/csv").SendString(formatAsCSV(res.CIDRs, "cidr"))
	}
	return c.JSON(res)
}

// Expand godoc
// @Summary      CIDR 反向展开为 IP 列表
// @Description  输入多个 CIDR 规则，返回覆盖的所有 IPv4 地址列表（去重、排序）。支持 ?format=text 或 format=csv 导出。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ExpandRequest  true  "请求体：cidrs 数组"
// @Param        format  query  string  false  "导出格式：text 或 csv（默认 JSON）"
// @Success      200  {object}  response.ExpandSuccess  "成功返回 IP 列表及数量"
// @Failure      400  {object}  response.ErrorBody  "EMPTY_CIDR_LIST / INVALID_CIDR / TOO_MANY_EXPAND_IPS"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/expand [post]
func (h *CIDRHandler) Expand(c *fiber.Ctx) error {
	var req dto.ExpandRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidCIDR, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Expand(&req)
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
	// 支持 ?format=text 或 format=csv
	format := c.Query("format")
	if format == "text" {
		return c.Type("text/plain").SendString(formatAsText(res.IPs))
	}
	if format == "csv" {
		return c.Type("text/csv").SendString(formatAsCSV(res.IPs, "ip"))
	}
	return c.JSON(res)
}

// Contains godoc
// @Summary      判断 IP 是否在 CIDR 内
// @Description  检查单个 IPv4 地址是否被指定的 CIDR 列表覆盖，返回是否包含及首个匹配的 CIDR。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ContainsRequest  true  "请求体：ip 与 cidrs"
// @Success      200  {object}  response.ContainsSuccess  "成功返回是否包含及匹配的 CIDR"
// @Failure      400  {object}  response.ErrorBody  "INVALID_IP_FOR_CHECK / EMPTY_CIDR_LIST"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/contains [post]
func (h *CIDRHandler) Contains(c *fiber.Ctx) error {
	var req dto.ContainsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPForCheck, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Contains(&req)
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

// Merge godoc
// @Summary      CIDR 列表合并为最小 CIDR
// @Description  输入多个 CIDR 规则，合并为最小 CIDR 集合（先展开为 IP 再聚合）。支持 ?format=text 或 format=csv 导出。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.MergeRequest  true  "请求体：cidrs 数组"
// @Param        format  query  string  false  "导出格式：text 或 csv（默认 JSON）"
// @Success      200  {object}  response.MergeSuccess  "成功返回合并后的 CIDR 列表"
// @Failure      400  {object}  response.ErrorBody  "EMPTY_CIDR_LIST / INVALID_CIDR / TOO_MANY_EXPAND_IPS"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/merge [post]
func (h *CIDRHandler) Merge(c *fiber.Ctx) error {
	var req dto.MergeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidCIDR, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Merge(&req)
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
	// 支持 ?format=text 或 format=csv
	format := c.Query("format")
	if format == "text" {
		return c.Type("text/plain").SendString(formatAsText(res.CIDRs))
	}
	if format == "csv" {
		return c.Type("text/csv").SendString(formatAsCSV(res.CIDRs, "cidr"))
	}
	return c.JSON(res)
}

// Set godoc
// @Summary      集合运算（差集/交集/并集）
// @Description  对两批 IP 或 CIDR 执行差集（A-B）、交集（A∩B）、并集（A∪B），可返回 ips 或再聚合为 cidrs。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.SetRequest  true  "请求体：a、b、op、output"
// @Success      200  {object}  response.SetSuccess  "成功返回运算结果"
// @Failure      400  {object}  response.ErrorBody  "INVALID_SET_OP / EMPTY_SET_INPUT"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/set [post]
func (h *CIDRHandler) Set(c *fiber.Ctx) error {
	var req dto.SetRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidSetOp, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Set(&req)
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

// Normalize godoc
// @Summary      IP/CIDR 列表规范化
// @Description  对 IP 或 CIDR 列表进行去重、排序、格式统一（如 CIDR 统一为 a.b.c.d/n）。
// @Tags         cidr
// @Accept       json
// @Produce      json
// @Param        body  body  dto.NormalizeRequest  true  "请求体：ips 或 cidrs 至少其一"
// @Success      200  {object}  response.NormalizeSuccess  "成功返回规范化后的列表"
// @Failure      400  {object}  response.ErrorBody  "EMPTY_IP_LIST"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/cidr/normalize [post]
func (h *CIDRHandler) Normalize(c *fiber.Ctx) error {
	var req dto.NormalizeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Normalize(&req)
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
