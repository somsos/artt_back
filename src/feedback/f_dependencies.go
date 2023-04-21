package feedback

import "users_api/src/helpers"

var fHandler = feedbackHandler{}
var fDAO = feedbackDAO{}

func LinkDependencies(dbHelperArg *helpers.DBHelper, apiHelperArg *helpers.ApiHelper) {
	//external
	fDAO.db = dbHelperArg.DB
	fHandler.apiHelper = apiHelperArg

	//internal
	fHandler.dao = &fDAO

}
