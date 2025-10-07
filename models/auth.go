package models

// AuthLevel type
type AuthLevel uint

const (

	// NoAuthLevel auth level
	NoAuthLevel AuthLevel = 0

	// ViewerAuthLevel auth level
	ViewerAuthLevel AuthLevel = 1

	// WriterAuthLevel auth level
	WriterAuthLevel AuthLevel = 2

	// SudoAuthLevel auth level
	SudoAuthLevel AuthLevel = 3

	// RegisteredDeviceAuthLevel auth level
	RegisteredDeviceAuthLevel AuthLevel = 5

	// DefaultAPIKeySize api key size
	DefaultAPIKeySize uint = 64
)

// APIKey model
type APIKey struct {
	Model
	APIKey    string    `gorm:"Column:api_key"`
	AuthLevel AuthLevel `gorm:"Column:auth_level"`
	Valid     bool      `gorm:"Column:valid"`
	Active    bool      `gorm:"Column:active"`
}

// //SetAPIKey set hashed api key
// func (a *APIKey) SetAPIKey(key string)(err error){
// 	keyH,err := utils.GeneratePasswordHash([]byte(key))
// 	if err !=  nil{
// 		return
// 	}
// 	a.APIKey = keyH
// 	return
// }

// //CheckAPIKey check hashed key
// func (a *APIKey) CheckAPIKey(key string)(ok bool){
// 	ok = utils.ComparePasswordHash(a.APIKey,[]byte(key))
// 	return
// }
