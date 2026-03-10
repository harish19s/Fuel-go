package domain

type Reg struct {
	Name     string `json:"name"`
	Phone    int64  `json:"phone"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Address  string `json:"address"`
	Pincode  int    `json:"pincode"`
	State    string `json:"state"`
}
