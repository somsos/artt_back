package orders

import (
	"fmt"
	"time"
	"users_api/src/errorss"
	"users_api/src/product"

	"gorm.io/gorm"
)

type Order struct {
	Id                         int            `json:"id"`
	IdUser                     int            `json:"idUser"`
	Lines                      []Lines        `json:"products" gorm:"-:all"`
	CreatedAt                  time.Time      `json:"created_at"`
	UpdatedAt                  time.Time      `json:"-"`
	DeletedAt                  gorm.DeletedAt `json:"-"`
	ConfirmedByClient          time.Time      `json:"confirmedPaymentByClient"`
	ConfirmedByStaff           time.Time      `json:"confirmedPaymentByStaff"`
	Paid                       uint           `json:"paid"`
	ShippingCostAprox          uint           `json:"shippingCostAprox"`
	NoteClient                 string         `json:"noteClient"`
	NoteStaffToClient          string         `json:"noteStaffToClient"`
	NoteStaffPrivate           string         `json:"noteStaffPrivate"`
	SentAt                     time.Time      `json:"sentAt"`
	ConfirmDeliveredAtByClient time.Time      `json:"confirmDeliveredAtByClient"`
	ConfirmDeliveredAtByStaff  time.Time      `json:"confirmDeliveredAtByStaff"`
	ShippingLink               string         `json:"shippingLink"`
}

func (Order) TableName() string {
	return "orders"
}

func (o Order) getIdsProduct() []int {
	productIds := []int{}
	for i := range o.Lines {
		productIds = append(productIds, o.Lines[i].IdProduct)
	}
	return productIds
}

func (Order) fromOrderResume(oRes OrderResume) Order {

	productsId := utils.FromStringIdsToIntArray(oRes.Products, "|")
	amounts := utils.FromStringIdsToIntArray(oRes.Amounts, "|")
	if len(productsId) != len(amounts) {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "products and amount and correspond"})
	}

	lines := []Lines{}
	for i2 := range productsId {
		newLine := Lines{
			IdOrder:   oRes.Id,
			IdProduct: productsId[i2],
			Amount:    amounts[i2],
		}
		lines = append(lines, newLine)
	}

	order := Order{
		Id:                oRes.Id,
		Lines:             lines,
		IdUser:            oRes.Id_user,
		CreatedAt:         oRes.Created_at,
		ConfirmedByClient: oRes.Confirmed_by_client,
		ConfirmedByStaff:  oRes.Confirmed_by_staff,
	}

	return order
}

func (o Order) getNewProductsAvailability(products []product.ProductModel, reduce bool) []product.ProductModel {
	newAvailabilities := []product.ProductModel{}
	for i := range o.Lines {
		pFound := product.ProductModel{}.FindOnArray(products, o.Lines[i].IdProduct)
		amountAvailable := int(pFound.Availability)
		amountRequired := o.Lines[i].Amount

		newAvailability := 0
		if reduce {
			if amountAvailable < amountRequired {
				msg := fmt.Sprintf("Producto '%v' agotado, disponibilidad %v, requerido %v", pFound.Name, amountAvailable, amountRequired)
				panic(errorss.ErrorResponseModel{HttpStatus: 412, Cause: msg})
			}
			newAvailability = amountAvailable - amountRequired
		} else {
			newAvailability = amountAvailable + amountRequired
		}

		pTemp := product.ProductModel{ID: o.Lines[i].IdProduct, Availability: uint(newAvailability)}

		newAvailabilities = append(newAvailabilities, pTemp)
	}

	return newAvailabilities
}

func (o Order) getTotal() (total uint) {
	for i := range o.Lines {
		unitaryPrice := o.Lines[i].PriceOnline
		amout := o.Lines[i].Amount
		total += uint(unitaryPrice * amout)
	}
	return total
}

type Lines struct {
	IdOrder      int            `json:"idOrder"`
	IdProduct    int            `json:"idProduct"`
	Amount       int            `json:"amount"`
	Name         string         `json:"name" gorm:"-:all"`
	PriceOnline  int            `json:"unitaryPrice" gorm:"-:all"`
	Manufacturer uint           `json:"manufacturer" gorm:"-:all"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `json:"deletedAt"`
}

func (Lines) TableName() string {
	return "orders_products"
}

type OrderResume struct {
	Id                  int
	Id_user             int
	Confirmed_by_client time.Time
	Confirmed_by_staff  time.Time
	Created_at          time.Time
	Products            string
	Amounts             string
}
