package orders

import (
	"math"
	"os/exec"
	"strconv"
	"strings"
	"users_api/src/errorss"

	"github.com/sirupsen/logrus"
)

type Shipping struct {
	boxKgWeight string `json:"-"`
	boxCMHigh   string `json:"-"`
	boxCMLong   string `json:"-"`
	boxCMWidth  string `json:"-"`

	quote string `json:"-"`

	ZipOrigin      string `json:"zipOrigin"`
	ZipDestination string `json:"zipDestination"`
}

func (shipping *Shipping) getEstafetaCostAprox() int {

	if shipping.boxCMHigh == "" ||
		shipping.boxCMLong == "" ||
		shipping.boxCMWidth == "" ||
		shipping.boxKgWeight == "" ||
		shipping.ZipDestination == "" ||
		shipping.ZipOrigin == "" ||
		shipping.quote == "" {

		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Error incomplete info. to calc shipping const on Estafeta"})
	}

	/*package info
	pacakageKgWeight := "5"
	// caja de zapatos
	CMHighPackage := "12"
	CMLongPackage := "32"
	CMWidthPackage := "20"

	//path info
	zipOri := "90300"
	zipDes := "07150"
	//cdmx: 07150, nuevoLeon: 27010, cananea-Sonora: 84620,  Quintana Roo-Cancún: 77500

	quote := "1"
	*/

	//req info
	token := "76swXw5gVSOzFQdRW8Hcj-HVslVn_gIX4IXCk76bpQkZxarlbzecF-oHrjOIDi7caxybgAAYJXYcgjnTc4-9VS8xcArQAqcecVzvLXGkQUI1"

	data := "__RequestVerificationToken=" + token +
		"&zipCodeOri=" + shipping.ZipOrigin +
		"&zipCodeDes=" + shipping.ZipDestination +
		"&typeRateQuote=" + shipping.quote +
		"&weightPackage=" + shipping.boxKgWeight +
		"&highPackage=" + shipping.boxCMHigh +
		"&longPackage=" + shipping.boxCMLong +
		"&widthPackage=" + shipping.boxCMWidth

	requestCMD := `curl 'https://cotizadorsitecorecms.azurewebsites.net/Cotizador/' \
  -X POST \
  -H 'User-Agent: Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/110.0' \
  -H 'Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8' \
  -H 'Accept-Language: en-US,en;q=0.5' \
  -H 'Accept-Encoding: gzip, deflate, br' -H 'Content-Type: application/x-www-form-urlencoded' \
  -H 'Origin: https://cotizadorsitecorecms.azurewebsites.net' \
  -H 'Connection: keep-alive' \
  -H 'Referer: https://cotizadorsitecorecms.azurewebsites.net/?lang=0' \
  -H 'Cookie: __RequestVerificationToken=NWNHMOMYRpplVMIb2BdZmAx_8_MjarSefNSSVThwrbXhfA_5gVuDQeX-zcu1p_M_lzk6TknNdpp6YRHb9c1ZjCTqk9KesEsYlGQsdFG1y9Q1; ARRAffinity=4a438dcdd7b5e55c39bf9aad1359c76c48fd83437f5256e4cee02ef734544404; ARRAffinitySameSite=4a438dcdd7b5e55c39bf9aad1359c76c48fd83437f5256e4cee02ef734544404' \
  -H 'Upgrade-Insecure-Requests: 1' \
  -H 'Sec-Fetch-Dest: iframe' \
  -H 'Sec-Fetch-Mode: navigate' \
  -H 'Sec-Fetch-Site: same-origin' \
  -H 'Sec-Fetch-User: ?1' \
  -H 'Pragma: no-cache' \
  -H 'Cache-Control: no-cache' \
  --data-raw '` + data + `' \
  | gunzip \
	| grep -oP '<div id="cost_total_0">\K[^<\/div>]+'`

	logrus.Info("Sending request to Estafeta to get shipping cost aproximation " + shipping.ZipOrigin + "-" + shipping.ZipDestination)
	cmd1, err1 := exec.Command("sh", "-c", requestCMD).Output()
	if err1 != nil {
		logrus.Error("Error calculating shipping cost aprox " + shipping.ZipOrigin + "-" + shipping.ZipDestination + ": " + requestCMD)
		panic(errorss.ErrorResponseModel{HttpStatus: 502, Cause: "Error requesting total aprox from Estafeta: " + err1.Error()})
	}
	logrus.Info("End request to Estafeta " + shipping.ZipOrigin + "-" + shipping.ZipDestination)
	estafetaResponse := string(cmd1)

	resp := strings.Trim(estafetaResponse, " ")
	resp = strings.Trim(resp, "\n")
	resp = strings.ReplaceAll(resp, ",", "")

	total, err3 := strconv.ParseFloat(resp, 32)
	if err3 != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 502, Cause: "Error addapting aprox total from estafeta: " + err3.Error()})
	}

	totalRound := int(math.Ceil(total))

	return totalRound

}
