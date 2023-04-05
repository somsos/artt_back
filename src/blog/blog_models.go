package blog

import (
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type BlogModel struct {
	Id                int            `json:"id"`
	Title             string         `json:"title" gorm:"unique;not null"`
	Body              string         `json:"body,omitempty" gorm:"not null"`
	Thumbnail         string         `json:"thumbnail,omitempty"`
	Author            string         `json:"author" gorm:"not null"`
	IdUser            uint           `json:"idUser"`
	Abstract          string         `json:"abstract" gorm:"not null;size:130"`
	Likes             int            `json:"likes" gorm:"-:all"`
	Comments          []BlogComment  `json:"comment,omitempty" gorm:"-:all"`
	CommentCount      int            `json:"commentCount" gorm:"-:all"`
	CommentsRating    float32        `json:"comments_rating" gorm:"-:all"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	OnHomeScreen      time.Time      `json:"onHomeScreen,omitempty"`
	OnHomeScreenAdmin time.Time      `json:"onHomeScreenAdmin,omitempty"`
	DeletedAt         gorm.DeletedAt `json:"-"`
	Visits            int            `json:"visits"`
	IsHidden          time.Time      `json:"isHidden,omitempty"`
	IsHiddenAdmin     time.Time      `json:"isHiddenAdmin,omitempty"`
}

func (BlogModel) TableName() string {
	return "blogs"
}

func (b BlogModel) getUrl() string {
	titleSlug := utils.ToSlug(b.Title)
	return fmt.Sprintf("%v/%v/%v-%v", constants.BackUrl, "blogs", titleSlug, b.Id)
}

func (BlogModel) fromResume(br BlogResume) BlogModel {
	comments := new(BlogComment).fromConcatIds(br.Comments)

	result := BlogModel{}

	result.Id = br.Id
	result.Title = br.Title
	result.Author = br.Author
	result.Abstract = br.Abstract
	result.CreatedAt = br.Created_at
	result.UpdatedAt = br.Updated_at
	result.OnHomeScreen = br.On_home_screen
	result.Likes = br.Likes
	result.Comments = comments
	result.CommentCount = len(comments)
	result.CommentsRating = br.Comments_rating
	result.IdUser = br.IdUser

	return result
}

func (b BlogModel) getCommentRating() {
	commentsAmount := len(b.Comments)

	var total int = 0
	for j := range b.Comments {
		total = total + b.Comments[j].Rating
		if b.Comments[j].ResponseTo > 0 {
			commentsAmount--
		}
	}

	if total == 0 && commentsAmount == 0 {
		b.CommentsRating = 0
	} else {
		b.CommentsRating = float32(total) / float32(commentsAmount)
	}
}

func (b BlogModel) getImageUrl() string {
	return fmt.Sprintf(constants.UrlBlogImage, strconv.Itoa(b.Id), b.UpdatedAt.Format(time.RFC3339))
}

func (b BlogModel) validate() string {
	if b.Title == "" {
		return "title is required"
	}

	if b.Body == "" {
		return "body is required"
	}

	return ""
}

type LikeBlog struct {
	FkBlog    int       `json:"fk_blog"`
	FKUser    int       `json:"fk_user"`
	CreatedAt time.Time `json:"created_at"`
}

func (LikeBlog) TableName() string {
	return "blog_likes"
}

type BlogComment struct {
	Id         int            `json:"identifier" gorm:"primaryKey"`
	IdUser     int            `json:"idUser"`
	IdBlog     int            `json:"IdBlog"`
	Text       string         `json:"text"`
	Rating     int            `json:"rating"`
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `json:"-"`
	ResponseTo int            `json:"responseTo" gorm:"default:null"`
	Nickname   string         `json:"nickname" gorm:"-:all"`
}

func (BlogComment) TableName() string {
	return "blog_comments"
}

func (BlogComment) fromConcatIds(concatIds string) []BlogComment {
	if concatIds == "" {
		return []BlogComment{}
	}
	imageIds := utils.FromStringIdsToIntArray(concatIds, "|")
	images := []BlogComment{}
	for i3 := range imageIds {
		images = append(images, BlogComment{Id: imageIds[i3]})
	}
	return images
}

type BlogResume struct {
	Id              int
	Title           string
	Author          string
	Abstract        string
	Created_at      time.Time
	Updated_at      time.Time
	On_home_screen  time.Time
	Likes           int
	Comments        string
	Comments_rating float32
	IdUser          uint
}
