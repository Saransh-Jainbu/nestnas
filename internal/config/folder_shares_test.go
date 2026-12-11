package config

import "testing"

func TestFolderSharesPersistAndRevokeOnAccountRemoval(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Setup("owner", "password123", t.TempDir(), GB); err != nil {
		t.Fatal(err)
	}
	if err := store.AddUser("recipient", "password123", GB, false); err != nil {
		t.Fatal(err)
	}
	grant, err := store.AddFolderShare("owner", "recipient", "photos", true)
	if err != nil {
		t.Fatal(err)
	}
	store, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if shares := store.FolderShares("recipient"); len(shares) != 1 || shares[0] != grant {
		t.Fatalf("stored shares = %+v, want %+v", shares, grant)
	}
	if err := store.DeleteFolderShare("unrelated", grant.ID); err != ErrNotFound {
		t.Fatalf("unrelated user revocation = %v, want ErrNotFound", err)
	}
	if err := store.DeleteUser("recipient"); err != nil {
		t.Fatal(err)
	}
	store, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if shares := store.FolderShares("owner"); len(shares) != 0 {
		t.Fatalf("account removal left grants: %+v", shares)
	}
}
