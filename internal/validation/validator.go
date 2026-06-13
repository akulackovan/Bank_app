package validation

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, fl.Field().String())
		return matched
	})

	validate.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		if len(password) < 6 {
			return false
		}
		matched := regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(password)
		return matched
	})

	validate.RegisterValidation("amount", func(fl validator.FieldLevel) bool {
		amount := fl.Field().Float()
		if amount <= 0 {
			return false
		}
		return amount*100 == float64(int64(amount*100))
	})
}

func ValidateStruct(s interface{}) map[string]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	errors := make(map[string]string)

	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		tag := err.Tag()
		param := err.Param()

		switch tag {
		case "required":
			errors[field] = "поле обязательно для заполнения"

		case "min":
			errors[field] = "должно быть не короче " + param + " символов"

		case "max":
			errors[field] = "должно быть не длиннее " + param + " символов"

		case "email":
			errors[field] = "некорректный формат email"

		case "username":
			errors[field] = "может содержать только буквы, цифры и символ подчеркивания"

		case "password":
			if password, ok := err.Value().(string); ok && len(password) < 6 {
				errors[field] = "должен быть не короче 6 символов"
			} else {
				errors[field] = "должен содержать заглавную букву, строчную букву и цифру"
			}

		default:
			errors[field] = "некорректное значение"
		}
	}

	return errors
}
