package service

import (
	"testing"

	"stokku/app/model"
)

func TestValidateCreateUser(t *testing.T) {
	valid := model.CreateUserRequest{
		Username: "kasir1", Email: "kasir1@stokku.local", Password: "Rahasia123", Role: "kasir",
	}
	if errs := ValidateCreateUser(valid); len(errs) != 0 {
		t.Errorf("user valid seharusnya lolos, dapat %v", errs)
	}
	invalid := model.CreateUserRequest{
		Username: "a", Email: "bukan-email", Password: "short", Role: "",
	}
	errs := ValidateCreateUser(invalid)
	for _, field := range []string{"username", "email", "password", "role"} {
		if errs[field] == "" {
			t.Errorf("field %s seharusnya ditolak", field)
		}
	}
}

func TestValidateReplaceUser(t *testing.T) {
	noPass := model.ReplaceUserRequest{Username: "kasir1", Email: "kasir1@stokku.local"}
	if errs := ValidateReplaceUser(noPass); len(errs) != 0 {
		t.Errorf("password opsional seharusnya lolos, dapat %v", errs)
	}
	weak := "password1"
	withWeak := model.ReplaceUserRequest{
		Username: "kasir1", Email: "kasir1@stokku.local", Password: &weak,
	}
	if errs := ValidateReplaceUser(withWeak); errs["password"] == "" {
		t.Error("password lemah seharusnya ditolak")
	}
	badEmail := model.ReplaceUserRequest{Username: "kasir1", Email: "salah"}
	if errs := ValidateReplaceUser(badEmail); errs["email"] == "" {
		t.Error("email salah seharusnya ditolak")
	}
}

func TestPatchUser(t *testing.T) {
	old := model.User{Username: "lama", Email: "lama@stokku.local", IsActive: true}
	if !IsEmptyPatchUser(model.PatchUserRequest{}) {
		t.Error("patch kosong harus terdeteksi")
	}
	name := "baru"
	active := false
	req := model.PatchUserRequest{Username: &name, IsActive: &active}
	if IsEmptyPatchUser(req) {
		t.Error("patch berisi tidak boleh dianggap kosong")
	}
	got := ApplyPatchUser(old, req)
	if got.Username != "baru" || got.Email != "lama@stokku.local" || got.IsActive {
		t.Errorf("hasil patch salah: %+v", got)
	}
	if errs := ValidatePatchUser(model.PatchUserRequest{Email: strPtr("salah")}); errs["email"] == "" {
		t.Error("email salah seharusnya ditolak")
	}
	if errs := ValidatePatchUser(req); len(errs) != 0 {
		t.Errorf("patch valid seharusnya lolos, dapat %v", errs)
	}
}

func TestValidateEmail(t *testing.T) {
	if ValidateEmail("admin@stokku.local") != "" {
		t.Error("email valid ditolak")
	}
	for _, email := range []string{"", "tanpa-at", "a@b", "a b@c.d"} {
		if ValidateEmail(email) == "" {
			t.Errorf("email %q seharusnya ditolak", email)
		}
	}
}

func strPtr(v string) *string { return &v }
