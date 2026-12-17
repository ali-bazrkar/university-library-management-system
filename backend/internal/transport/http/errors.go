package httpapi

import (
	"errors"
	"net/http"

	"library/internal/domain"
)

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, "اطلاعات وارد شده نامعتبر است"
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, "نام کاربری یا رمز عبور نادرست است"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "دسترسی مجاز نیست"
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "مورد یافت نشد"
	case errors.Is(err, domain.ErrUsernameTaken):
		return http.StatusConflict, "این نام کاربری قبلاً ثبت شده است"
	case errors.Is(err, domain.ErrISBNTaken):
		return http.StatusConflict, "این شابک قبلاً ثبت شده است"
	case errors.Is(err, domain.ErrBookUnavailable):
		return http.StatusConflict, "کتاب در حال حاضر موجود نیست"
	case errors.Is(err, domain.ErrBookHasActiveLoan):
		return http.StatusConflict, "کتاب در امانت است"
	case errors.Is(err, domain.ErrLoanAlreadyReturned):
		return http.StatusConflict, "این امانت قبلاً بازگردانده شده است"
	default:
		return http.StatusInternalServerError, "خطای داخلی سرور"
	}
}

func writeDomainError(w http.ResponseWriter, err error) {
	status, msg := mapError(err)
	writeError(w, status, msg)
}
