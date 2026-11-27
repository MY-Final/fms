package asset

import "testing"

func TestPinyinConversion(t *testing.T) {
	if value := FullPinyin("苹果 手机 iPhone 15"); value != "pingguoshoujiiphone15" {
		t.Fatalf("unexpected full pinyin: %s", value)
	}
	if value := Initials("苹果 手机 iPhone 15"); value != "pgsjiphone15" {
		t.Fatalf("unexpected initials: %s", value)
	}
}

func TestFileNameRules(t *testing.T) {
	if value := CleanFileName(`C:\tmp\..\报告.pdf`); value != "报告.pdf" {
		t.Fatalf("unexpected file name: %s", value)
	}
	if extensionOf("报告.PDF") != "pdf" {
		t.Fatal("extension should be lower case")
	}
	if allowedExtension("pdf", []string{"jpg", "PDF"}) != true {
		t.Fatal("pdf should be allowed")
	}
	if allowedExtension("exe", []string{"jpg", "pdf"}) {
		t.Fatal("exe should be rejected")
	}
}

func TestStatusAndKind(t *testing.T) {
	if !validKind("DURABLE") || validKind("OTHER") {
		t.Fatal("kind validation broken")
	}
	if !validStatus("DEPLETED") || validStatus("UNKNOWN") {
		t.Fatal("status validation broken")
	}
}
