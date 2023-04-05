package helpers

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/joho/godotenv"
)

var CommonTemplates = []TemplateModel{
	{
		Name:       "not-found",
		PagePath:   "templates/common/not-found.gohtml",
		LayoutPath: LAYOUT_A,
	},
	{
		Name:       "fatal-error",
		PagePath:   "templates/common/fatal-error.gohtml",
		LayoutPath: LAYOUT_A,
	},
}

var CorsConf = cors.New(cors.Config{
	AllowOrigins:  []string{"*"},
	AllowMethods:  []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	AllowHeaders:  []string{"Content-Type, Content-Length, Accept-Encoding, Token, accept, origin, X-Requested-With"},
	ExposeHeaders: []string{"Content-Type, Content-Length, Accept-Encoding, Token, accept, origin"},

	MaxAge: 12 * time.Hour,
})

type Constants struct {
	AdminUserId         uint
	Url                 string
	Domain              string
	Protocol            string
	SiteName            string
	Port                string
	ApiPrefix           string
	Env                 string
	BackUrl             string
	UrlBlogImage        string
	UrlProductImage     string
	DatabaseCredentials DBCredentials
	FrontVersion        string
	StaticFolder        string
	WebComponentsFolder string
	JwtSecret           string
	SMTP                SMTPCredentials
	PaymentInfo         PaymentInfomation
	SslInfo             SslInformation
	DateToDelete        int
}

type SMTPCredentials struct {
	Host     string
	Port     int
	Username string
	Password string
}

type DBCredentials struct {
	host     string
	user     string
	pass     string
	dbname   string
	port     string
	timezone string
}

type PaymentInfomation struct {
	Clabe    string
	Owner    string
	BankName string
	Concept  string
	CardNum  string
}

type SslInformation struct {
	Cert string
	Key  string
}

func (*Constants) getWhatEnvFileUse() string {
	host_type := os.Getenv("ARTT_HOST")
	if host_type == "" {
		panic("enviroment variable ARTT_HOST not found please define it with 'export ARTT_HOST=\"local or remote\"' ")
	}

	if host_type != "local" && host_type != "remote" {
		panic("enviroment variable ARTT_HOST expected \"local\" or \"remote\" and got: " + host_type)
	}

	if host_type == "local" {
		return ".env.local"
	} else {
		return ".env"
	}
}

func (c *Constants) LoadConstants() {
	envFile := c.getWhatEnvFileUse()

	err := godotenv.Load(envFile)
	if err != nil {
		log.Fatalf("Some error occured. Err: %s", err)
	}
	c.Env = os.Getenv("ENV")
	c.Url = os.Getenv("URL")

	c.loadRoutesInfoInfo()
	c.loadDBCredentials()
	c.loadStaticInfo()
	c.loadPaymantInfo()
	c.loadSMTPInfo()
	c.loadSSLInfo()

	c.DateToDelete = 1902
}

func (c *Constants) IsProduction() bool {
	return c.Env == "PRODUCTION"
}

func (c *Constants) IsLocal() bool {
	return c.Env == "local"
}

func (*Constants) AvalaibleEnviroments() string {
	return "local, PRODUCTION"
}

func (c *Constants) loadPaymantInfo() {
	c.PaymentInfo.Clabe = os.Getenv("PAYMENT_INFO_CLABE")
	c.PaymentInfo.Owner = os.Getenv("PAYMENT_INFO_OWNER")
	c.PaymentInfo.BankName = os.Getenv("PAYMENT_INFO_BANK_NAME")
	c.PaymentInfo.Concept = os.Getenv("PAYMENT_INFO_CONCEPT")
	c.PaymentInfo.CardNum = os.Getenv("PAYMENT_INFO_CARD_NUM")
}

func (c *Constants) loadDBCredentials() {
	c.DatabaseCredentials.host = os.Getenv("DB_HOST")
	c.DatabaseCredentials.user = os.Getenv("DB_USER")
	c.DatabaseCredentials.pass = os.Getenv("DB_PASS")
	c.DatabaseCredentials.port = os.Getenv("DB_PORT")
	c.DatabaseCredentials.dbname = os.Getenv("DB_NAME")
	c.DatabaseCredentials.timezone = os.Getenv("TIMEZONE")
}

func (c *Constants) loadStaticInfo() {
	c.FrontVersion = os.Getenv("FRONT_VERSION")
	c.StaticFolder = os.Getenv("STATIC_FOLDER")
	c.WebComponentsFolder = os.Getenv("WEB_COMPONENTS_FOLDER")
}

func (c *Constants) loadSMTPInfo() {
	c.SMTP.Host = os.Getenv("SMTP_HOST")
	smtpPort, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		panic(err)
	}
	c.SMTP.Port = smtpPort
	c.SMTP.Username = os.Getenv("SMTP_USERNAME")
	c.SMTP.Password = os.Getenv("SMTP_PASSWORD")
}

func (c *Constants) loadRoutesInfoInfo() {
	c.Domain = os.Getenv("DOMAIN")
	c.Port = os.Getenv("PORT")
	c.Protocol = os.Getenv("PROTOCOL")
	token_secret = os.Getenv("JWT_SECRET")

	c.ApiPrefix = "/api"
	tempPort := ""
	if c.Port != "443" {
		tempPort = ":" + c.Port
	}
	c.BackUrl = c.Protocol + "://" + c.Url + tempPort

	c.UrlBlogImage = c.BackUrl + c.ApiPrefix + "/blogs/%v/image?updatedAt=%v"
	c.UrlProductImage = c.BackUrl + c.ApiPrefix + "/products/image/%v?updatedAt=%v"
}

func (c *Constants) loadSSLInfo() {
	c.SslInfo.Cert = os.Getenv("SSL_CERT")
	c.SslInfo.Key = os.Getenv("SSL_KEY")
}
