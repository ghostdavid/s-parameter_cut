package components

import (
	"github.com/egoist/mygo"
)

func Confirm(parent *mygo.Window, title, detail, action string) bool {
	r, e := mygo.Dialog.Message(mygo.MessageOptions{Parent: parent, Type: mygo.MessageQuestion, Title: title, Message: title, Detail: detail, Buttons: []string{action, "取消"}, DefaultButton: 1, CancelButton: 1})
	return e == nil && r.Button == 0
}
func Notify(parent *mygo.Window, title, msg string) {
	mygo.Dialog.Message(mygo.MessageOptions{Parent: parent, Type: mygo.MessageInfo, Title: title, Message: title, Detail: msg, Buttons: []string{"确定"}})
}
