package web

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/EgorTur/rakinovosibirsk.ru/backend/internal/domain"
)

type createOrderRequest struct {
	Customer struct {
		Name          string `json:"name"`
		Phone         string `json:"phone"`
		Email         string `json:"email"`
		ContactMethod string `json:"contact_method"`
	} `json:"customer"`
	Fulfillment struct {
		Method    string `json:"method"`
		Address   string `json:"address"`
		DesiredAt string `json:"desired_at"`
	} `json:"fulfillment"`
	Comment string `json:"comment"`
	Items   []struct {
		ProductID int64 `json:"product_id"`
		Quantity  int   `json:"quantity"`
	} `json:"items"`
	Consent bool   `json:"consent"`
	Company string `json:"company"` // honeypot, must stay empty
}

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func normalizePhone(raw string) string {
	raw = strings.TrimSpace(raw)
	var b strings.Builder
	for i, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func phoneDigitCount(raw string) int {
	n := 0
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}

// validateOrderRequest checks the payload and returns normalized params plus field errors.
func validateOrderRequest(req createOrderRequest) (domain.CreateOrderParams, map[string]string) {
	fields := make(map[string]string)
	params := domain.CreateOrderParams{}

	params.Customer.Name = strings.TrimSpace(req.Customer.Name)
	if n := utf8.RuneCountInString(params.Customer.Name); n < 2 || n > 100 {
		fields["customer.name"] = "Укажите имя (от 2 до 100 символов)"
	}

	params.Customer.Phone = normalizePhone(req.Customer.Phone)
	if n := phoneDigitCount(params.Customer.Phone); n < 10 || n > 15 {
		fields["customer.phone"] = "Укажите телефон в формате +7 913 000-00-00"
	}

	params.Customer.Email = strings.TrimSpace(req.Customer.Email)
	if params.Customer.Email != "" {
		if len(params.Customer.Email) > 254 || !emailPattern.MatchString(params.Customer.Email) {
			fields["customer.email"] = "Укажите корректный email"
		}
	}

	params.Customer.ContactMethod = strings.TrimSpace(req.Customer.ContactMethod)
	if params.Customer.ContactMethod == "" {
		params.Customer.ContactMethod = "phone"
	}
	switch params.Customer.ContactMethod {
	case "phone", "whatsapp", "telegram":
	default:
		fields["customer.contact_method"] = "Выберите способ связи"
	}

	params.Fulfillment.Method = strings.TrimSpace(req.Fulfillment.Method)
	switch params.Fulfillment.Method {
	case "delivery", "pickup":
	default:
		fields["fulfillment.method"] = "Выберите способ получения"
	}

	params.Fulfillment.Address = strings.TrimSpace(req.Fulfillment.Address)
	if params.Fulfillment.Method == "delivery" {
		if n := utf8.RuneCountInString(params.Fulfillment.Address); n < 5 || n > 300 {
			fields["fulfillment.address"] = "Укажите адрес доставки"
		}
	} else {
		params.Fulfillment.Address = ""
	}

	params.Fulfillment.DesiredAt = strings.TrimSpace(req.Fulfillment.DesiredAt)
	if utf8.RuneCountInString(params.Fulfillment.DesiredAt) > 100 {
		fields["fulfillment.desired_at"] = "Слишком длинное значение даты и времени"
	}

	params.Comment = strings.TrimSpace(req.Comment)
	if utf8.RuneCountInString(params.Comment) > 1000 {
		fields["comment"] = "Комментарий не длиннее 1000 символов"
	}

	if !req.Consent {
		fields["consent"] = "Нужно согласие на обработку персональных данных"
	}

	if len(req.Items) == 0 {
		fields["items"] = "Корзина пуста"
	} else if len(req.Items) > 50 {
		fields["items"] = "Слишком много позиций в заказе"
	}
	params.Items = make([]domain.OrderItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		if item.ProductID <= 0 {
			fields["items"] = "Некорректный товар в корзине"
			break
		}
		if item.Quantity < 1 || item.Quantity > 100 {
			fields["items"] = "Некорректное количество товара"
			break
		}
		params.Items = append(params.Items, domain.OrderItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	return params, fields
}
