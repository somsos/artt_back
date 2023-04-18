package product

import (
	"fmt"
	"math"
	"time"
	"users_api/src/errorss"
	"users_api/src/tags"

	"gorm.io/gorm"
)

type ProductModel struct {
	ID                int            `json:"id" gorm:"primaryKey"`
	Name              string         `json:"name" gorm:"size:60"`
	Price             int            `json:"price"`
	PriceOnline       int            `json:"priceOnline"`
	Description       string         `json:"description" gorm:"size:160"`
	Likes             int            `json:"likes" gorm:"-:all"`
	Images            []ProductImage `json:"images,omitempty" gorm:"foreignKey:ID"`
	Comments          []Comment      `json:"comments,omitempty" gorm:"-:all"`
	OnHomeScreen      time.Time      `json:"onHomeScreen,omitempty"`
	OnHomeScreenAdmin time.Time      `json:"onHomeScreenAdmin,omitempty"`
	CommentCount      int            `json:"commentCount" gorm:"-:all"`
	CommentsRating    float32        `json:"commentsRating" gorm:"-:all"`
	DeletedAt         gorm.DeletedAt `json:"-"`
	Manufacturer      uint           `json:"manufacturer"`
	IsHidden          time.Time      `json:"isHidden,omitempty"`
	IsHiddenAdmin     time.Time      `json:"isHiddenAdmin,omitempty"`
	Availability      uint           `json:"availability"`
	KgWeight          float32        `json:"kgWeight"`
	CmWidth           float32        `json:"cmWidth"`
	CmHeight          float32        `json:"cmHeight"`
	CmDepth           float32        `json:"cmDepth"`
	Visits            int            `json:"visits"`
	Tags              []tags.Tag     `json:"tags" gorm:"many2many:products_tags;foreignKey:id;joinForeignKey:id_product;References:id;joinReferences:id_tag"`

	/*
		category
			material
		weight: = KGM
		: {
			"@type": "quantitativeValue"
			"unitCode": "KGM"
			"value": 0.50
		}
			width
			height
			depth

	*/
}

func (ProductModel) TableName() string {
	return "products"
}

func (ProductModel) FindOnArray(products []ProductModel, IdProduct int) ProductModel {
	for i2 := range products {
		if products[i2].ID == IdProduct {
			return products[i2]
		}
	}
	panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "product not found in array"})
}

func (ProductModel) fromProductResume(r ProductResume) ProductModel {
	comments := new(Comment).fromConcatIds(r.Comments)
	images := new(ProductImage).fromConcatIds(r.Images)
	tags := new(tags.Tag).FromConcat(r.Tags)

	p := ProductModel{}
	p.ID = r.Id
	p.Name = r.Name
	p.Description = r.Description
	p.PriceOnline = r.PriceOnline
	p.Availability = r.Availability
	p.Comments = comments
	p.CommentCount = len(comments)
	p.Images = images
	p.Likes = r.Likes
	p.CommentsRating = r.Comments_rating
	p.Manufacturer = r.Manufacturer
	p.Tags = tags

	return p
}

func (p ProductModel) getCommentRating() (rating float32) {
	count := len(p.Comments)

	//get average rating
	var total int = 0
	for j := range p.Comments {
		total = total + p.Comments[j].Stars
		if p.Comments[j].ResponseTo > 0 {
			count--
		}
	}

	if total == 0 && count == 0 {
		rating = 0
	} else {
		rating = float32(total) / float32(count)
	}

	return rating
}

// WARNING: this func must be sync with calcOnlinePrice of browser in js
func (p *ProductModel) calcOnlinePrice() {
	//ganancias por venta 10%
	forSoldQuota := float64(p.Price) * 0.1

	//gastos de mantenimiento 10%
	ITCosts := float64(p.Price) * 0.1

	totalNoRound := forSoldQuota + ITCosts

	totalRounded := int(math.Ceil(totalNoRound/5) * 5)

	p.PriceOnline = p.Price + totalRounded

}

func (p *ProductModel) getUrl() string {
	slugName := utils.ToSlug(p.Name)
	url := fmt.Sprintf("%v/productos/%v-%v", constants.BackUrl, slugName, p.ID)
	return url
}

type ProductImage struct {
	ID        int            `json:"id_image" gorm:"primaryKey"`
	FkProduct int            `json:"fk_product,omitempty"`
	MimeType  string         `json:"mime_type,omitempty" gorm:"size:15"`
	Base64    string         `json:"base64,omitempty"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"updated_at,omitempty"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

func (ProductImage) TableName() string {
	return "product_images"
}

func (ProductImage) fromConcatIds(concatIds string) []ProductImage {
	if concatIds == "" {
		return []ProductImage{}
	}
	imageIds := utils.FromStringIdsToIntArray(concatIds, "|")
	images := []ProductImage{}
	for i3 := range imageIds {
		images = append(images, ProductImage{ID: imageIds[i3]})
	}
	return images
}

/* Like */

type LikeProduct struct {
	FkProduct int       `json:"fk_product"`
	FKUser    int       `json:"fk_user"`
	CreatedAt time.Time `json:"created_at"`
}

func (LikeProduct) TableName() string {
	return "product_likes"
}

type Comment struct {
	Id         int            `json:"id" gorm:"primaryKey"`
	IdUser     int            `json:"idUser"`
	Nickname   string         `json:"nickname" gorm:"-:all"`
	IdTarget   int            `json:"idTarget"`
	Content    string         `json:"content"`
	Stars      int            `json:"stars"`
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `json:"-"`
	ResponseTo int            `json:"responseTo" gorm:"default:null"`
}

func (Comment) fromConcatIds(concatIds string) []Comment {
	if concatIds == "" {
		return []Comment{}
	}
	commentsId := utils.FromStringIdsToIntArray(concatIds, "|")
	comments := []Comment{}
	for i2 := range commentsId {
		comments = append(comments, Comment{Id: commentsId[i2]})
	}
	return comments
}

func (c *Comment) cleanAndValidateNewComment(isResponse bool) {
	//the id it's going to be enerated by the database
	c.Id = 0

	if len(c.Content) <= 5 {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "content: must have at leat 5 characters"})
	}

	if c.IdUser <= 0 {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "idUser: required"})
	}

	if c.IdTarget <= 0 {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "IdTarget: required"})
	}

	if isResponse {
		//the response can't have stars
		c.Stars = 0

		if c.ResponseTo <= 0 {
			panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "responseTo: required"})
		}

	} else {
		c.ResponseTo = 0

		if c.IdTarget <= 0 {
			panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "stats: required"})
		}
	}

}

func (Comment) TableName() string {
	return "product_comments"
}

type ProductResume struct {
	Id              int
	Name            string
	Description     string
	PriceOnline     int
	Comments        string
	Images          string
	Likes           int
	Availability    uint
	Comments_rating float32
	Manufacturer    uint
	Tags            string
}
