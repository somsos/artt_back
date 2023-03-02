package helpers

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const dbName = "/artt/dep/postal_codes_db.txt"

type Place struct {
	State    string
	Municipe string
	Code     string
}

func (p *Place) GetByCP() error {
	err0 := p.existBD()
	if err0 != nil {
		return err0
	}

	err1 := p.validateCode()
	if err1 != nil {
		return err1
	}

	code := fmt.Sprintf("%v", p.Code)
	command := "cat " + dbName + " | grep '" + code + "' | head -n1 | cut -d '|' -f1,4,5"
	cmd, err2 := exec.Command("sh", "-c", command).Output()
	if err2 != nil {
		return err2
	}

	resp := string(cmd)
	if resp == "" {
		return errors.New("Code not found")
	}

	respPart := strings.Split(resp, "|")
	for i := range respPart {
		respPart[i] = strings.TrimSpace(respPart[i])
	}

	var err3 error
	p.Code = respPart[0]
	if err3 != nil {
		return err3
	}
	p.Municipe = respPart[1]
	p.State = respPart[2]
	return nil
}

func (p *Place) validateCode() error {
	_, err1 := strconv.Atoi(p.Code)
	if err1 != nil {
		return errors.New(fmt.Sprintf("-is not a number, %v\n", p.Code))
	}

	if len(p.Code) == 4 {
		return errors.New(fmt.Sprintf("-code must have five digits, %v\n", p.Code))
	}
	return nil
}

func (p *Place) existBD() error {
	if _, err := os.Stat(dbName); errors.Is(err, os.ErrNotExist) {
		return errors.New("Problem stat file " + dbName + ": " + err.Error())
	}
	return nil
}
