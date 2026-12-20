package siblings

import "net/http"

func Handler(r *http.Request, id string) string { return id }
