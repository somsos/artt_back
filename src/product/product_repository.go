package product

import (
	"time"
	"users_api/src/errorss"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm/clause"
)

type ProductRepository struct{}

const _IMAGE_ASO = "Image"

func (pr ProductRepository) findAll(filter string) *[]ProductModel {
	allProducts := []ProductModel{}
	dbHelper.DB.Order("id").Where(filter).Find(&allProducts)
	pr.cleanRepitedOnHomeScreen(&allProducts)

	for i := range allProducts {
		//add image struct only with the id
		pr.findProductImages(&allProducts[i])

		//add num of likes
		likes := pr.findAllLikesOfProduct(allProducts[i].ID)
		countLikes := len(likes)
		allProducts[i].Likes = countLikes

		//add count and raiting comments
		comments := pr.findAllCommentsOfProduct(allProducts[i].ID)
		rating := allProducts[i].getCommentRating()
		allProducts[i].CommentsRating = rating
		allProducts[i].CommentCount = len(comments)

	}

	return &allProducts
}

func (pr ProductRepository) findAllProductResume(homeScreen bool) *[]ProductModel {

	allProductsResume := []ProductResume{}
	q := "select id, name, description, price_online, comments, images, likes, availability, comments_rating from products_resume"
	if homeScreen {
		q += " where on_home_screen is not null"
	}
	dbHelper.DB.Raw(q).Scan(&allProductsResume)

	allProducts := []ProductModel{}
	for i := range allProductsResume {
		newProduct := new(ProductModel).fromProductResume(allProductsResume[i])
		allProducts = append(allProducts, newProduct)
	}

	return &allProducts
}

func (pr ProductRepository) addVisit(idProduct int) {
	tx := dbHelper.DB.Exec("UPDATE products SET visits = visits + 1 WHERE id = ?", idProduct)
	if tx.Error != nil {
		logrus.Warn("Error to add visit to product", tx.Error.Error())
	}
}

func (pr ProductRepository) cleanRepitedOnHomeScreen(allProducts *[]ProductModel) {
	for i := range *allProducts {
		for j := range *allProducts {
			diferentProduct := (*allProducts)[i].ID != (*allProducts)[j].ID
			sameDate := (*allProducts)[i].OnHomeScreen.Equal((*allProducts)[j].OnHomeScreen)
			if diferentProduct && sameDate {
				(*allProducts)[j].OnHomeScreen = time.Time{}
			}
		}
	}
}

func (ProductRepository) findProductImages(p *ProductModel) {
	//dbHelper.DB.Create(toSave)
	allImages := []ProductImage{}
	dbHelper.DB.Select("id, updated_at").Where("fk_product = ?", p.ID).Find(&allImages)
	p.Images = allImages
}

func (pr ProductRepository) save(toSave *ProductModel) *ProductModel {
	//dbHelper.DB.Create(toSave)
	toSave.Images = []ProductImage{}
	omits := []string{}
	if toSave.OnHomeScreen.Year() <= 1 {
		omits = append(omits, "on_home_screen")
	}
	toSave.calcOnlinePrice()
	tx := dbHelper.DB.Omit(clause.Associations).Omit(omits...).Create(toSave)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error al guardar producto"})
	}
	pr.avoidZeroDatesInDBInProduct(toSave)
	return toSave
}

func (pr ProductRepository) FindByIds(ids []int) (products []ProductModel) {
	tx1 := dbHelper.DB.Unscoped().Find(&products, ids)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding products by Ids: " + tx1.Error.Error()})
	}
	return products
}

func (pr ProductRepository) FindById(id int) (finded *ProductModel) {
	finded = &ProductModel{}
	dbHelper.DB.Find(finded, id)
	if finded.ID <= 0 {
		return nil
	}

	pr.findProductImages(finded)
	likes := pr.findAllLikesOfProduct(finded.ID)
	countLikes := len(likes)
	finded.Likes = countLikes

	finded.Comments = pr.findAllCommentsOfProduct(finded.ID)

	rating := finded.getCommentRating()
	finded.CommentsRating = rating
	finded.CommentCount = len(finded.Comments)

	return finded
}

func (pr ProductRepository) delete(toDelete *ProductModel) *ProductModel {
	tx := dbHelper.DB.Delete(toDelete)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleteing product"})
	}

	//delete comments of the product
	comments2 := pr.findAllCommentsOfProduct(toDelete.ID)
	if len(comments2) > 0 {
		tx2 := dbHelper.DB.Delete(comments2)
		if tx2.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleteing comments product"})
		}
	}

	//mark as deleted product images
	pr.findProductImages(toDelete)
	if len(toDelete.Images) > 0 {
		tx3 := dbHelper.DB.Delete(toDelete.Images)
		if tx3.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting product images"})
		}
	}

	return toDelete
}

func (pr ProductRepository) update(oldInfo, newInfo *ProductModel) *ProductModel {
	newInfo.calcOnlinePrice()
	tx := dbHelper.DB.Model(&oldInfo).Omit(clause.Associations).Updates(&newInfo)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error updating product"})
	}
	newInfo.ID = oldInfo.ID
	pr.avoidZeroDatesInDBInProduct(newInfo)
	return newInfo
}

func (pr ProductRepository) UpdateAvailability(product ProductModel) {
	tx1 := dbHelper.DB.Model(&product).Update("availability", product.Availability)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error updating availability"})
	}
}

//=========images

func (ProductRepository) findImageByIdImage(idImage int) *ProductImage {
	image := &ProductImage{}
	dbHelper.DB.Preload(_IMAGE_ASO).Find(image, idImage)
	if image.ID <= 0 {
		return nil
	}
	return image
}

func (ProductRepository) saveImage(idProduct int, newImage *ProductImage) *ProductImage {
	/*
		image := ProductImage{}
		dbHelper.DB.Find(&image, idProduct)
		if image.ID > 0 {
			dbHelper.DB.Delete(&image, idProduct)
		}
	*/
	newImage.FkProduct = idProduct
	newImage.ID = 0
	tx := dbHelper.DB.Create(newImage)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving image product"})
	}
	newImage.Base64 = ""
	return newImage
}

func (ProductRepository) deleteImageIdImage(idImage int) (toDel *ProductImage) {
	finded := ProductImage{}
	dbHelper.DB.Select("id", "updated_at").First(&finded, idImage)
	if finded.ID <= 0 {
		return nil
	}

	tx := dbHelper.DB.Delete(&toDel, finded.ID)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting image product"})
	}

	return &finded
}

//=========likes

func (ProductRepository) findUserLikes(idUser int) []LikeProduct {
	finds := []LikeProduct{}
	dbHelper.DB.Where("fk_user = ?", idUser).Find(&finds)
	return finds
}

func (ProductRepository) findAllLikesOfProduct(idProduct int) (allLikes []LikeProduct) {
	dbHelper.DB.Where("fk_product = ?", idProduct).Find(&allLikes)
	return allLikes
}

func (ps ProductRepository) addLike(idProduct int, idUser int) int {
	toSave := &LikeProduct{
		FkProduct: idProduct,
		FKUser:    idUser,
	}
	dbHelper.DB.Create(toSave)

	allLikes := ps.findAllLikesOfProduct(toSave.FkProduct)
	return len(allLikes)
}

func (ps ProductRepository) removeLike(idProduct int, idUser int) int {
	toDel := LikeProduct{}
	dbHelper.DB.Where("fk_product = ? AND fk_user = ?", idProduct, idUser).First(&toDel)

	if toDel.FkProduct >= 1 {
		dbHelper.DB.Where("created_at = ?", toDel.CreatedAt).Delete(&toDel)
	}

	allLikes := ps.findAllLikesOfProduct(idProduct)
	return len(allLikes)
}

// =========comment
func (ProductRepository) findAllCommentsOfProduct(idProduct int) (comments []Comment) {
	dbHelper.DB.Where("id_target = ?", idProduct).Find(&comments)
	return comments
}

func (ProductRepository) addComment(toAdd Comment) Comment {
	tx := dbHelper.DB.Create(&toAdd)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving comment product"})
	}

	return toAdd
}

func (ProductRepository) findProductComment(idComment int) (finded *Comment) {
	dbHelper.DB.First(&finded, idComment)
	if finded.Id == 0 {
		return nil
	}

	return finded
}

func (pr ProductRepository) deleteComment(idComment int) {
	tx := dbHelper.DB.Delete(&Comment{}, idComment)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting product comment"})
	}

	pr.deleteResponsesOfComment(idComment)
}

func (ProductRepository) deleteResponsesOfComment(idComment int) {
	responsesOfComment := []Comment{}
	tx := dbHelper.DB.Where("response_to = ?", idComment).Find(&responsesOfComment)
	if tx.Error != nil {
		if tx.Error.Error() == "record not found" {
			return
		}
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding responses of product comment"})
	}

	var idsToDel []int
	for i := range responsesOfComment {
		idsToDel = append(idsToDel, responsesOfComment[i].Id)
	}

	if len(idsToDel) >= 1 {
		tx2 := dbHelper.DB.Delete(&responsesOfComment, idsToDel)
		if tx2.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting responses of product comment"})
		}
	}
}

func (ProductRepository) addResponse(responseReceived *Comment) {
	tx := dbHelper.DB.Create(&responseReceived)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving response comment product"})
	}
}

func (ProductRepository) findAllComments() (all *[]Comment) {
	tx := dbHelper.DB.Order("created_at DESC").Order("created_at").Find(&all)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error getting all comments"})
	}
	return all
}

// Utils

func (ProductRepository) avoidZeroDatesInDBInProduct(p *ProductModel) {
	if p.OnHomeScreen.IsZero() {
		dbHelper.DB.Model(&p).Omit(clause.Associations).Update("on_home_screen", nil)
	}
	if p.IsHidden.IsZero() {
		dbHelper.DB.Model(&p).Omit(clause.Associations).Update("is_hidden", nil)
	}
	if p.IsHiddenAdmin.IsZero() {
		dbHelper.DB.Model(&p).Omit(clause.Associations).Update("is_hidden_admin", nil)
	}
}
