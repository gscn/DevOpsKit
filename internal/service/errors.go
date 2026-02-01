package service

import (
	"errors"

	"DevOpsKit/pkg/response"
)

// AggregateError 业务错误接口
type AggregateError interface {
	error
	Code() string
	ResponseBody() response.ErrorBody
}

type aggregateError struct {
	code string
	msg  string
}

func (e *aggregateError) Error() string {
	return e.msg
}

// Code 返回错误码
func (e *aggregateError) Code() string {
	return e.code
}

func (e *aggregateError) ResponseBody() response.ErrorBody {
	return response.ErrorBody{
		Error: response.ErrDetail{
			Code:    e.code,
			Message: e.msg,
		},
	}
}

// AsAggregateError 将 error 转为 AggregateError 接口
func AsAggregateError(err error) (AggregateError, bool) {
	var ae *aggregateError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

// CIDR 相关
var (
	errEmptyList        = &aggregateError{code: response.CodeEmptyIPList, msg: "IP list is empty"}
	errTooManyIPs       = &aggregateError{code: response.CodeTooManyIPs, msg: "too many IPs"}
	errNoValidIP        = &aggregateError{code: response.CodeInvalidIPInput, msg: "no valid IPv4"}
	errEmptyCIDRList    = &aggregateError{code: response.CodeEmptyCIDRList, msg: "CIDR list is empty"}
	errNoValidCIDR      = &aggregateError{code: response.CodeInvalidCIDR, msg: "invalid CIDR"}
	errTooManyExpandIPs = &aggregateError{code: response.CodeTooManyExpandIPs, msg: "too many IPs after expand"}
	errInvalidIPCheck   = &aggregateError{code: response.CodeInvalidIPForCheck, msg: "invalid IP for contains check"}
	errInvalidSetOp     = &aggregateError{code: response.CodeInvalidSetOp, msg: "invalid set operation"}
	errEmptySetInput    = &aggregateError{code: response.CodeEmptySetInput, msg: "set A or B is empty"}
)

// ASN 相关
var (
	errASNDisabled     = &aggregateError{code: response.CodeASNDisabled, msg: "ASN lookup is disabled"}
	errASNTooManyIPs   = &aggregateError{code: response.CodeASNTooManyIPs, msg: "too many IPs for ASN lookup"}
	errASNLookupFailed = &aggregateError{code: response.CodeASNLookupFailed, msg: "ASN lookup failed"}
	errEmptyASNList    = &aggregateError{code: response.CodeEmptyASNList, msg: "ASN list is empty"}
	errTooManyASNs     = &aggregateError{code: response.CodeTooManyASNs, msg: "too many ASNs"}
	errEmptyFilter     = &aggregateError{code: response.CodeEmptyFilter, msg: "filter is empty"}
)
