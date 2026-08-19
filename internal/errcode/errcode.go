package errcode

// Domain error codes
const (
	CodeOK            = 0
	CodeBadRequest    = 40000
	CodeForbidden     = 40300
	CodeNotFound      = 40400
	CodeConflict      = 40900
	CodeUnprocessable = 42200
	CodeInternal      = 50000
)

// CodeError pairs an HTTP status with a business code.
type CodeError struct {
	HTTPStatus int
	Code       int
	Message    string
}

func (e *CodeError) Error() string { return e.Message }

func New(httpStatus, code int, msg string) *CodeError {
	return &CodeError{HTTPStatus: httpStatus, Code: code, Message: msg}
}

func BadRequest(msg string) *CodeError {
	return New(400, CodeBadRequest, msg)
}

func Forbidden(msg string) *CodeError {
	return New(403, CodeForbidden, msg)
}

func NotFound(msg string) *CodeError {
	return New(404, CodeNotFound, msg)
}

func Conflict(msg string) *CodeError {
	return New(409, CodeConflict, msg)
}

func Unprocessable(msg string) *CodeError {
	return New(422, CodeUnprocessable, msg)
}

// ReimbursementBudgetExceeded reports an approval-time budget constraint.
func ReimbursementBudgetExceeded() *CodeError {
	return Unprocessable("报销金额超过社团剩余预算")
}

// FreezeBudgetExceeded reports a budget freeze that exceeds available funds.
func FreezeBudgetExceeded() *CodeError {
	return Unprocessable("冻结金额超过社团剩余预算")
}

func Internal(msg string) *CodeError {
	return New(500, CodeInternal, msg)
}
