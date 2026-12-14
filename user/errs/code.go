// Author: Lutong.li
package errs

const (
	UserInvalidInput        = 401001 //UserInvalidInput 这是一个非常含糊的错误码，代表用户相关的API参数不对
	UserInternalServerError = 501001 // UserInternalServerError 这是一个非常函数的错误码。代表用户模块系统内部错误
	UserInvalidOrPassword   = 401002 // UserInvalidOrPassword 用户输入的账号或者密码不对
	UserDuplicateEmail      = 401003 // UserDuplicateEmail 邮箱冲突
)
