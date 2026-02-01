package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"DevOpsKit/internal/dto"
	"DevOpsKit/internal/service"
	"DevOpsKit/pkg/response"
)

// ASNHandler ASN 反查 HTTP 接口层
type ASNHandler struct {
	svc *service.ASNService
}

// NewASNHandler 创建 ASN 反查处理器
func NewASNHandler(svc *service.ASNService) *ASNHandler {
	return &ASNHandler{svc: svc}
}

// Lookup godoc
// @Summary      ASN 反查
// @Description  根据 IPv4 地址批量查询 AS 号、机构、国家等（使用 ip-api.com 批量接口）。需配置 asn.enabled=true。
// @Description  支持两种输入方式：1) ips 数组；2) raw 多行/逗号/空格分隔的 IP 文本。两者可同时使用，会自动去重合并。
// @Description  支持 ?format=text 或 format=csv 导出纯文本/CSV。
// @Tags         asn
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ASNLookupRequest  true  "请求体：ips 数组 和/或 raw 文本"
// @Param        format  query  string  false  "导出格式：text 或 csv（默认 JSON）"
// @Success      200  {object}  response.ASNLookupSuccess  "成功返回各 IP 的 ASN/机构/国家"
// @Failure      400  {object}  response.ErrorBody  "ASN_DISABLED / ASN_TOO_MANY_IPS / INVALID_IP_INPUT / ASN_LOOKUP_FAILED"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/asn/lookup [post]
func (h *ASNHandler) Lookup(c *fiber.Ctx) error {
	var req dto.ASNLookupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Lookup(&req)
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
		return c.Type("text/plain").SendString(formatASNAsText(res.Results))
	}
	if format == "csv" {
		return c.Type("text/csv").SendString(formatASNAsCSV(res.Results))
	}
	return c.JSON(res)
}

// formatASNAsText 将 ASN 查询结果转为纯文本（每行：ip asn org country）
func formatASNAsText(items []response.ASNLookupResult) string {
	var lines []string
	for _, r := range items {
		if r.OK {
			lines = append(lines, r.IP+"\t"+r.ASN+"\t"+r.Org+"\t"+r.Country)
		} else {
			lines = append(lines, r.IP+"\t-\t-\t-\t"+r.Note)
		}
	}
	return strings.Join(lines, "\n")
}

// formatASNAsCSV 将 ASN 查询结果转为 CSV（带表头）
func formatASNAsCSV(items []response.ASNLookupResult) string {
	var b strings.Builder
	b.WriteString("ip,asn,org,country,ok,note\n")
	for _, r := range items {
		ok := "true"
		if !r.OK {
			ok = "false"
		}
		// 转义 CSV 字段中的双引号和逗号
		org := escapeCSV(r.Org)
		country := escapeCSV(r.Country)
		note := escapeCSV(r.Note)
		b.WriteString(r.IP + "," + r.ASN + "," + org + "," + country + "," + ok + "," + note + "\n")
	}
	return b.String()
}

// escapeCSV 对 CSV 字段进行转义
func escapeCSV(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}

// Stats godoc
// @Summary      ASN 聚类统计
// @Description  输入 IP 列表，按 ASN 聚合统计（count、占比、示例 IP），返回 top N 个 ASN。
// @Description  支持 ips 数组或 raw 多行/逗号/空格分隔文本，两者可同时使用。
// @Tags         asn
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ASNStatsRequest  true  "请求体：ips 或 raw，可选 top_n、sample_size"
// @Success      200  {object}  response.ASNStatsSuccess  "成功返回 ASN 分组统计"
// @Failure      400  {object}  response.ErrorBody  "ASN_DISABLED / ASN_TOO_MANY_IPS / INVALID_IP_INPUT / ASN_LOOKUP_FAILED"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/asn/stats [post]
func (h *ASNHandler) Stats(c *fiber.Ctx) error {
	var req dto.ASNStatsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Stats(&req)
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

// AggregateByASN godoc
// @Summary      按 ASN 分组聚合 CIDR
// @Description  输入 IP 列表，按 ASN 分组后各组做 CIDR 聚合，可选返回 iptables/nginx/cloudflare 等格式。
// @Description  支持 ips 数组或 raw 多行/逗号/空格分隔文本，两者可同时使用。
// @Tags         asn
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ASNAggregateRequest  true  "请求体：ips 或 raw，可选 output_formats"
// @Success      200  {object}  response.ASNAggregateSuccess  "成功返回按 ASN 分组的 CIDR 列表"
// @Failure      400  {object}  response.ErrorBody  "ASN_DISABLED / ASN_TOO_MANY_IPS / INVALID_IP_INPUT / ASN_LOOKUP_FAILED"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/asn/aggregate [post]
func (h *ASNHandler) AggregateByASN(c *fiber.Ctx) error {
	var req dto.ASNAggregateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.AggregateByASN(&req)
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

// Prefixes godoc
// @Summary      查询 ASN 宣告的 IP 前缀
// @Description  输入 AS 号列表，返回各 ASN 宣告的 IPv4（可选 IPv6）前缀列表（使用 BGPView API）。
// @Tags         asn
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ASNPrefixesRequest  true  "请求体：asns 数组，可选 include_ipv6"
// @Success      200  {object}  response.ASNPrefixesSuccess  "成功返回各 ASN 的前缀列表"
// @Failure      400  {object}  response.ErrorBody  "ASN_DISABLED / EMPTY_ASN_LIST / ASN_PREFIXES_FAILED"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/asn/prefixes [post]
func (h *ASNHandler) Prefixes(c *fiber.Ctx) error {
	var req dto.ASNPrefixesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Prefixes(&req)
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

// Filter godoc
// @Summary      按 ASN/国家/机构过滤 IP 列表
// @Description  输入 IP 列表和过滤条件（ASN、国家、机构），返回满足条件的 IP 子集或聚合为 CIDR。
// @Description  支持 ips 数组或 raw 多行/逗号/空格分隔文本，两者可同时使用。
// @Tags         asn
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ASNFilterRequest  true  "请求体：ips 或 raw，filter 条件，output 类型"
// @Success      200  {object}  response.ASNFilterSuccess  "成功返回过滤后的 IP 或 CIDR 列表"
// @Failure      400  {object}  response.ErrorBody  "ASN_DISABLED / ASN_TOO_MANY_IPS / INVALID_IP_INPUT / ASN_LOOKUP_FAILED"
// @Failure      500  {object}  response.ErrorBody  "INTERNAL_ERROR"
// @Router       /v1/asn/filter [post]
func (h *ASNHandler) Filter(c *fiber.Ctx) error {
	var req dto.ASNFilterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{
			Error: response.ErrDetail{Code: response.CodeInvalidIPInput, Message: "Invalid request body"},
		})
	}
	res, err := h.svc.Filter(&req)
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
