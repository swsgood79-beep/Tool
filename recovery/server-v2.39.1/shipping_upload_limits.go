package main

import "strings"

func shippingPhotoRequestLimit(path string) int64 {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	photo := len(parts) == 5 && parts[0] == "work" && parts[2] == "shipping-early" && number(parts[3]) > 0 && parts[4] == "save"
	if len(parts) == 3 && parts[0] == "shipping-photo-admin" && number(parts[1]) > 0 && parts[2] == "save" {
		photo = true
	}
	if len(parts) == 3 && parts[0] == "shipping-archive-admin" && (parts[2] == "save" || parts[2] == "add-photos") {
		photo = true
	}
	if len(parts) == 4 && parts[0] == "shipping-records" && (parts[3] == "save" || parts[3] == "add-photos") {
		photo = true
	}
	if photo {
		return int64(shippingPhotoLimit*8+4) << 20
	}
	return 48 << 20
}
