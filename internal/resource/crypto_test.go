package resource

import "testing"

func TestSecretCipherRoundTrip(t *testing.T) {
	cipher, err := newSecretCipher("test-encryption-secret-with-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.seal("https://pan.baidu.com/s/secret")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "https://pan.baidu.com/s/secret" {
		t.Fatal("plaintext was not encrypted")
	}
	decrypted, err := cipher.open(encrypted)
	if err != nil || decrypted != "https://pan.baidu.com/s/secret" {
		t.Fatalf("round trip = %q, %v", decrypted, err)
	}
}
