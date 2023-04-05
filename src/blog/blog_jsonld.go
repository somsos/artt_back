package blog

import (
	"fmt"
	"strconv"
	"time"
)

func BlogModelToArrayJSONLD(blogsM []BlogModel) BlogsWrapperJSONLD {

	var blogListA = []BlogJSONLD{}
	for _, b := range blogsM {
		newBlog := new(BlogJSONLD)
		newBlog.Init(b, true)
		blogListA = append(blogListA, *newBlog)
	}

	return BlogsWrapperJSONLD{
		Val: BlogsJSONLD{
			Context:         "https://schema.org",
			Type:            "ItemList",
			ItemListElement: blogListA,
		},
	}
}

func (b BlogComment) toJsonLD() CommentJSONLD {
	reviewTemp := CommentJSONLD{
		Type:          "review",
		Identifier:    fmt.Sprint(b.Id),
		IdUser:        b.IdUser,
		Text:          b.Text,
		DatePublished: b.CreatedAt.Format(time.RFC3339),
		ResponseTo:    b.ResponseTo,
		Author: Author{
			Type: "Person",
			Name: b.Nickname,
		},
		ReviewRating: ReviewRating{
			Type:        "Rating",
			BestRating:  5,
			WorstRating: 1,
			RatingValue: uint8(b.Rating),
		},
	}
	return reviewTemp
}

func BlogModelToJSONLDWrapped(b BlogModel) BlogWrapperJSONLD {
	newBlog := new(BlogJSONLD)
	newBlog.Init(b, false)

	wrap := BlogWrapperJSONLD{
		Val: *newBlog,
	}

	return wrap
}

type BlogsWrapperJSONLD struct {
	Val BlogsJSONLD
}

type BlogWrapperJSONLD struct {
	Val BlogJSONLD
}

type BlogsJSONLD struct {
	Context         string       `json:"@context"`
	Type            string       `json:"@type"`
	ItemListElement []BlogJSONLD `json:"itemListElement"`
}

type BlogJSONLD struct {
	Type           string          `json:"@type"`
	Context        string          `json:"@context,omitempty"`
	Identifier     string          `json:"identifier"`
	Headline       string          `json:"headline"`
	Abstract       string          `json:"abstract"`
	ArticleBody    string          `json:"articleBody"`
	DatePublished  string          `json:"datePublished"`
	DateModified   string          `json:"dateModified"`
	Image          string          `json:"image"`
	Author         Author          `json:"author"`
	Comments       []CommentJSONLD `json:"comment"`
	CommentCount   int             `json:"commentCount"`
	CommentsRating float32         `json:"comments_rating"`
	Likes          int             `json:"likes"`
	OnHomeScreen   time.Time       `json:"onHomeScreen,omitempty"`
	Url            string          `json:"url"`
}

type CommentJSONLD struct {
	Type          string       `json:"@type"`
	Identifier    string       `json:"identifier"`
	IdUser        int          `json:"idUser"`
	Text          string       `json:"text"`
	DatePublished string       `json:"datePublished"`
	ReviewRating  ReviewRating `json:"reviewRating"`
	ResponseTo    int          `json:"responseTo"`
	Author        Author       `json:"author"`
}

func (blogJsonLD *BlogJSONLD) Init(b BlogModel, isInList bool) {
	if !isInList {
		blogJsonLD.Context = "https://schema.org"
	}
	blogJsonLD.Type = "article"
	blogJsonLD.Identifier = strconv.Itoa(b.Id)
	blogJsonLD.Headline = b.Title
	blogJsonLD.Image = b.getImageUrl()
	blogJsonLD.Abstract = b.Abstract
	blogJsonLD.ArticleBody = b.Body
	blogJsonLD.Likes = b.Likes
	blogJsonLD.DatePublished = b.CreatedAt.Format(time.RFC3339)
	blogJsonLD.DateModified = b.UpdatedAt.Format(time.RFC3339)
	blogJsonLD.CommentCount = b.CommentCount
	blogJsonLD.CommentsRating = b.CommentsRating
	blogJsonLD.Url = b.getUrl()
	blogJsonLD.Author = Author{
		Type: "Person",
		Name: b.Author,
	}

	commentsJsonLD := []CommentJSONLD{}
	for i := range b.Comments {
		reviewTemp := b.Comments[i].toJsonLD()
		commentsJsonLD = append(commentsJsonLD, reviewTemp)
	}
	blogJsonLD.Comments = commentsJsonLD
}

type Author struct {
	Type string `json:"@type"`
	Name string `json:"name"`
}

type ReviewRating struct {
	Type        string `json:"@type"`
	BestRating  uint8  `json:"bestRating"`
	RatingValue uint8  `json:"ratingValue"`
	WorstRating uint8  `json:"worstRating"`
}
