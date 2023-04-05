package blog

import (
	"strings"
	"time"
	"users_api/src/errorss"

	"github.com/sirupsen/logrus"
)

type IBlogRepository interface {
	findAll(filter string) *[]BlogModel
	findAllForClientList(homeScreen bool) *[]BlogModel
	addVisit(idBlog int)

	save(newBlog *BlogModel) *BlogModel
	update(oldInfo, newInfo *BlogModel) *BlogModel
	findById(id int) *BlogModel
	delete(toDel *BlogModel) *BlogModel

	findUserBlogLikes(idUser int) []LikeBlog
	addLike(idBlog int, iduser int) int
	removeLike(idProduct int, idUser int) int

	findAllComments() []BlogComment
	findBlogComment(idComment int) *BlogComment
	addComment(toAdd BlogComment) BlogComment
	deleteComment(toDel *BlogComment)
}

type BlogRepository struct {
}

func (br BlogRepository) findAll(filter string) *[]BlogModel {
	all := []BlogModel{}
	dbHelper.DB.
		Select("id", "title", "author", "id_user", "abstract", "visits",
			"created_at", "updated_at", "on_home_screen_admin", "on_home_screen",
			"is_hidden", "is_hidden_admin",
		).
		Where(filter).
		Find(&all)
	for i := range all {
		likes := br.findAllLikesOfBlog(all[i].Id)
		likesCount := len(likes)
		all[i].Likes = likesCount
	}

	for i := range all {
		comments := br.findAllCommentsOfBlog(all[i].Id)
		all[i].CommentCount = len(comments)
		all[i].getCommentRating()
	}

	return &all
}

func (pr BlogRepository) findAllForClientList(homeScreen bool) *[]BlogModel {

	allBlogsResume := []BlogResume{}
	q := `select * from blogs_resume`
	if homeScreen {
		q += " where on_home_screen != '0001-01-01 00:00:00' and on_home_screen_admin != '0001-01-01 00:00:00'"
	}
	dbHelper.DB.Raw(q).Scan(&allBlogsResume)

	//casting
	allBlogs := []BlogModel{}

	for i := range allBlogsResume {
		newProduct := new(BlogModel).fromResume(allBlogsResume[i])
		allBlogs = append(allBlogs, newProduct)
	}

	return &allBlogs
}

func (BlogRepository) save(newBlog *BlogModel) *BlogModel {
	omits := []string{}
	if newBlog.OnHomeScreen.Year() <= 1 {
		omits = append(omits, "on_home_screen")
	}

	tx := dbHelper.DB.Omit(omits...).Create(newBlog)
	if tx.Error != nil {
		handleTxError(tx.Error)
	}

	return newBlog
}

func (br BlogRepository) update(oldInfo, newInfo *BlogModel) *BlogModel {
	tx := dbHelper.DB.Model(&oldInfo).Updates(&newInfo)
	if tx.Error != nil {
		handleTxError(tx.Error)
	}

	br.updateBlogDate(newInfo.OnHomeScreen, "on_home_screen", oldInfo.Id)
	br.updateBlogDate(newInfo.OnHomeScreenAdmin, "on_home_screen_admin", oldInfo.Id)
	br.updateBlogDate(newInfo.IsHidden, "is_hidden", oldInfo.Id)
	br.updateBlogDate(newInfo.IsHiddenAdmin, "is_hidden_admin", oldInfo.Id)
	br.setNullToDeleteDates(oldInfo)

	return oldInfo
}

func (_ BlogRepository) setNullToDeleteDates(p *BlogModel) {
	if p.IsHidden.Year() == constants.DateToDelete {
		p.IsHidden = time.Time{}
	}

	if p.IsHiddenAdmin.Year() == constants.DateToDelete {
		p.IsHiddenAdmin = time.Time{}
	}

	if p.OnHomeScreen.Year() == constants.DateToDelete {
		p.OnHomeScreen = time.Time{}
	}

	if p.OnHomeScreenAdmin.Year() == constants.DateToDelete {
		p.OnHomeScreenAdmin = time.Time{}
	}
}

func (_ BlogRepository) updateBlogDate(toUpdate time.Time, datePropertyName string, idProduct int) {
	if toUpdate.Year() == constants.DateToDelete {
		tx3 := dbHelper.DB.Exec("update blogs set "+datePropertyName+"='0001-01-01 00:00:00' where id = ?;", idProduct)
		if tx3.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error updating blogs." + datePropertyName + ":" + tx3.Error.Error()})
		}
	}
}

func (br BlogRepository) delete(toDel *BlogModel) *BlogModel {
	tx := dbHelper.DB.Delete(toDel, toDel.Id)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleteting blog"})
	}

	//mark as deleted comments of blog
	commentsBlog := br.findAllCommentsOfBlog(toDel.Id)
	if len(commentsBlog) > 0 {
		tx := dbHelper.DB.Delete(commentsBlog)
		if tx.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleteting comments blog"})
		}
	}

	return toDel
}

func (br BlogRepository) findById(id int) *BlogModel {
	finded := BlogModel{}
	dbHelper.DB.Find(&finded, id)

	if finded.Id == 0 {
		return nil
	}

	likes := br.findAllLikesOfBlog(finded.Id)
	likesCount := len(likes)
	finded.Likes = likesCount

	comments := br.findAllCommentsOfBlog(finded.Id)
	finded.Comments = comments

	return &finded
}

func handleTxError(txErr error) {
	isUserFault := strings.Contains(strings.ToLower(txErr.Error()), `unique constraint`)
	if isUserFault {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "That title already exist, try a different title"})
	}
	panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving blog"})
}

// likes

func (BlogRepository) findUserBlogLikes(idUser int) []LikeBlog {
	finds := []LikeBlog{}
	dbHelper.DB.Where("fk_user = ?", idUser).Find(&finds)
	return finds
}

func (BlogRepository) findAllLikesOfBlog(idBlog int) (allLikes []LikeBlog) {
	dbHelper.DB.Where("fk_blog = ?", idBlog).Find(&allLikes)
	return allLikes
}

func (ps BlogRepository) addLike(idBlog int, idUser int) int {
	toSave := &LikeBlog{
		FkBlog: idBlog,
		FKUser: idUser,
	}
	dbHelper.DB.Create(toSave)

	allLikes := ps.findAllLikesOfBlog(toSave.FkBlog)
	return len(allLikes)
}

func (ps BlogRepository) removeLike(idBlog int, idUser int) int {
	toDel := LikeBlog{}
	dbHelper.DB.Where("fk_blog = ? AND fk_user = ?", idBlog, idUser).First(&toDel)

	if toDel.FkBlog >= 1 {
		dbHelper.DB.Where("created_at = ?", toDel.CreatedAt).Delete(&toDel)
	}

	allLikes := ps.findAllLikesOfBlog(idBlog)
	return len(allLikes)
}

// comments
func (BlogRepository) findAllCommentsOfBlog(idBlog int) (allComments []BlogComment) {
	dbHelper.DB.Where("id_blog = ?", idBlog).Find(&allComments)
	return allComments
}

func (BlogRepository) addComment(toAdd BlogComment) BlogComment {
	tx := dbHelper.DB.Create(&toAdd)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving comment blog"})
	}

	return toAdd
}

func (BlogRepository) findBlogComment(idComment int) (finded *BlogComment) {
	dbHelper.DB.First(&finded, idComment)
	if finded.Id == 0 {
		return nil
	}

	return finded
}

func (br BlogRepository) deleteComment(toDel *BlogComment) {
	tx := dbHelper.DB.Delete(&toDel)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting blog comment"})
	}

	if toDel.ResponseTo == 0 {
		br.deleteResponsesOfComment(toDel.Id)
	}
}

func (BlogRepository) deleteResponsesOfComment(idComment int) {
	responsesOfComment := []BlogComment{}
	tx := dbHelper.DB.Where("response_to = ?", idComment).Find(&responsesOfComment)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding responses of product comment"})
	}

	if len(responsesOfComment) <= 0 {
		return
	}

	tx2 := dbHelper.DB.Delete(&responsesOfComment)
	if tx2.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting responses of product comment"})
	}
}

func (BlogRepository) findAllComments() []BlogComment {
	all := []BlogComment{}
	tx := dbHelper.DB.Order("created_at DESC").Find(&all)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding all blog comments"})
	}
	return all
}

func (pr BlogRepository) addVisit(idBlog int) {
	tx := dbHelper.DB.Exec("UPDATE blogs SET visits = visits + 1 WHERE id = ?", idBlog)
	if tx.Error != nil {
		logrus.Warn("Error to add visit to blog", tx.Error.Error())
	}
}
