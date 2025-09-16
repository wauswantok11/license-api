package module

import (
	"github.com/sirupsen/logrus"

	"license-api/app"
	"license-api/module/frontweb"
)
 
func Create(app *app.Context) error {
	
	if err := frontweb.Create(app); err != nil {
		logrus.Errorln("[x] Create FrontWeb module error -: ", err)
		return err
	}else{
		logrus.Println("[*] Create FrontWeb module")
	}
 
	return nil
}
