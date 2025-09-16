package twid

import (
	"testing"
)

func TestNationalID(t *testing.T) {
	nationalIDOptions := ValidationOptions{
		NationalID: true,
		// All others false by default
	}
	validator := NewValidator(nationalIDOptions)

	t.Run("should validate correct national ID numbers", func(t *testing.T) {
		validIDs := []string{
			"A123456789", "F131104093", "O158238845",
			"N116247806", "L122544270", "C180661564", "Y123456788",
		}

		for _, id := range validIDs {
			info, err := validator.Parse(id)
			if err != nil || !info.IsValid {
				t.Errorf("Expected %s to be valid, but got error: %v", id, err)
			}
		}
	})

	t.Run("should invalidate incorrect national ID numbers", func(t *testing.T) {
		invalidIDs := []string{
			"A12345678",  // wrong length
			"a123456789", // lowercase
			"A123456788", // wrong checksum
			"F131104091", // wrong checksum
			"O158238842", // wrong checksum
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})

	t.Run("should invalidate national ID when nationalId option is false", func(t *testing.T) {
		disabledValidator := NewValidator(ValidationOptions{}) // all false
		_, err := disabledValidator.Parse("A123456789")
		if err == nil {
			t.Errorf("Expected error when nationalId option is disabled")
		}
	})
}

func TestOldFormatResidentCertificate(t *testing.T) {
	oldFormatOptions := ValidationOptions{
		OldResidentCertificate: true,
		// All others false by default
	}
	validator := NewValidator(oldFormatOptions)

	t.Run("should validate correct old format UI numbers", func(t *testing.T) {
		validIDs := []string{
			"AB23456789", "AA00000009", "AB00207171",
			"AC03095424", "BD01300667", "CC00151114",
			"HD02717288", "TD00251124", "AD30196818",
		}

		for _, id := range validIDs {
			info, err := validator.Parse(id)
			if err != nil || !info.IsValid {
				t.Errorf("Expected %s to be valid, but got error: %v", id, err)
			}
		}
	})

	t.Run("should invalidate incorrect old format UI numbers", func(t *testing.T) {
		invalidIDs := []string{
			"AA1234567",  // wrong length
			"aa00000009", // lowercase
			"AA00000000", // wrong checksum
			"FG31104091", // wrong checksum
			"OY58238842", // wrong checksum
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})

	t.Run("should only accept strings with second letter in [A-D]", func(t *testing.T) {
		invalidIDs := []string{
			"2123456789", // starts with number
			"1A23456789", // starts with number
			"A123456789", // second char is number
			"AE23456785", // second char is E
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})
}

func TestNewFormatResidentCertificate(t *testing.T) {
	newFormatOptions := ValidationOptions{
		NewForeignOrStateless:    true,
		NewStatelessResident:     true,
		NewHKMacaoResident:       true,
		NewMainlandChinaResident: true,
	}
	validator := NewValidator(newFormatOptions)

	t.Run("should only accept strings beginning with English letter", func(t *testing.T) {
		invalidIDs := []string{
			"2123456789", // starts with number
			"1A23456789", // starts with number
			"AA23456789", // two letters at start
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})

	t.Run("should invalidate when first number is not 8 or 9", func(t *testing.T) {
		invalidIDs := []string{
			"A323456789", "A423456789",
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})

	t.Run("should validate correct new format UI numbers", func(t *testing.T) {
		validIDs := []string{
			"A800000014", "A900207177", "A803095426",
			"B801300667", "C800151116", "H802717288",
			"T900251126", "A930196810",
		}

		for _, id := range validIDs {
			info, err := validator.Parse(id)
			if err != nil || !info.IsValid {
				t.Errorf("Expected %s to be valid, but got error: %v", id, err)
			}
		}
	})

	t.Run("should invalidate incorrect new format UI numbers", func(t *testing.T) {
		invalidIDs := []string{
			"a800000009", // lowercase
			"A800000000", // wrong checksum
			"F931104091", // wrong checksum
			"O958238842", // wrong checksum
		}

		for _, id := range invalidIDs {
			info, err := validator.Parse(id)
			if err == nil && info.IsValid {
				t.Errorf("Expected %s to be invalid, but it was valid", id)
			}
		}
	})
}

func TestSpecificNewFormatTypes(t *testing.T) {
	t.Run("foreign or stateless resident", func(t *testing.T) {
		options := ValidationOptions{
			NewForeignOrStateless: true,
		}
		validator := NewValidator(options)

		info, err := validator.Parse("A800000014")
		if err != nil || !info.IsValid {
			t.Errorf("Expected A800000014 to be valid for foreign or stateless resident")
		}
	})

	t.Run("stateless resident", func(t *testing.T) {
		options := ValidationOptions{
			NewStatelessResident: true,
		}
		validator := NewValidator(options)

		info, err := validator.Parse("A870000015")
		if err != nil || !info.IsValid {
			t.Errorf("Expected A870000015 to be valid for stateless resident")
		}
	})

	t.Run("HK/Macao resident", func(t *testing.T) {
		options := ValidationOptions{
			NewHKMacaoResident: true,
		}
		validator := NewValidator(options)

		info, err := validator.Parse("A880000018")
		if err != nil || !info.IsValid {
			t.Errorf("Expected A880000018 to be valid for HK/Macao resident")
		}
	})

	t.Run("mainland China resident", func(t *testing.T) {
		options := ValidationOptions{
			NewMainlandChinaResident: true,
		}
		validator := NewValidator(options)

		info, err := validator.Parse("A890000011")
		if err != nil || !info.IsValid {
			t.Errorf("Expected A890000011 to be valid for mainland China resident")
		}
	})
}

func TestDefaultOptions(t *testing.T) {
	t.Run("should validate various ID types by default", func(t *testing.T) {
		testCases := []struct {
			id       string
			expected bool
		}{
			{"A123456789", true},  // national ID
			{"AB23456789", true},  // old format UI
			{"A800000014", true},  // foreign or stateless
			{"A870000015", true},  // stateless resident
			{"A880000018", true},  // HK/Macao resident
			{"A890000011", true},  // mainland China resident
			{"A123456780", false}, // wrong checksum
		}

		for _, tc := range testCases {
			result := IsValid(tc.id)
			if result != tc.expected {
				t.Errorf("IsValid(%s) = %v, expected %v", tc.id, result, tc.expected)
			}
		}
	})
}

func TestGeneralValidation(t *testing.T) {
	t.Run("should invalidate incorrect formats", func(t *testing.T) {
		invalidIDs := []string{
			"1234567890", // all numbers
			"",           // empty string
		}

		for _, id := range invalidIDs {
			if IsValid(id) {
				t.Errorf("Expected %s to be invalid", id)
			}
		}
	})

	t.Run("should only accept strings with length 10", func(t *testing.T) {
		invalidIDs := []string{
			"A1234567899", // too long
			"A12345678",   // too short
		}

		for _, id := range invalidIDs {
			if IsValid(id) {
				t.Errorf("Expected %s to be invalid due to wrong length", id)
			}
		}
	})

	t.Run("should only accept strings beginning with English letter", func(t *testing.T) {
		invalidIDs := []string{
			"2123456789",
			"1123456789",
		}

		for _, id := range invalidIDs {
			if IsValid(id) {
				t.Errorf("Expected %s to be invalid (doesn't start with letter)", id)
			}
		}
	})

	t.Run("should return false if first number is not in [1,2,8,9] or [A-D]", func(t *testing.T) {
		invalidIDs := []string{
			"A323456789", "A423456789", "A523456789",
			"A623456789", "A723456789",
		}

		for _, id := range invalidIDs {
			if IsValid(id) {
				t.Errorf("Expected %s to be invalid (wrong second character)", id)
			}
		}
	})
}

func TestParsedInfo(t *testing.T) {
	validator := NewValidator(DefaultValidationOptions())

	t.Run("should parse national ID info correctly", func(t *testing.T) {
		info, err := validator.Parse("A123456789")
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if info.Region != TaipeiCity {
			t.Errorf("Expected region to be 台北市, got %s", info.Region)
		}
		if info.Gender != Male {
			t.Errorf("Expected gender to be 男, got %s", info.Gender)
		}
		if info.IsForeigner {
			t.Errorf("Expected IsForeigner to be false")
		}
		if info.Type != NationalID {
			t.Errorf("Expected IDType to be NationalID, got %v", info.Type)
		}
		if info.SerialNo != "2345678" {
			t.Errorf("Expected SerialNo to be 2345678, got %s", info.SerialNo)
		}
		if info.Checksum != 9 {
			t.Errorf("Expected Checksum to be 9, got %d", info.Checksum)
		}
	})

	t.Run("should parse female national ID info correctly", func(t *testing.T) {
		info, err := validator.Parse("F225681689")
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if info.Gender != Female {
			t.Errorf("Expected gender to be 女, got %s", info.Gender)
		}
	})

	t.Run("should parse old resident certificate info correctly", func(t *testing.T) {
		info, err := validator.Parse("AA00000009")
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !info.IsForeigner {
			t.Errorf("Expected IsForeigner to be true")
		}
		if info.Type != OldResidentCertificate {
			t.Errorf("Expected IDType to be OldResidentCertificate, got %v", info.Type)
		}
	})

	t.Run("should parse new resident certificate info correctly", func(t *testing.T) {
		info, err := validator.Parse("A800000014")
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !info.IsForeigner {
			t.Errorf("Expected IsForeigner to be true")
		}
		if info.Gender != Male {
			t.Errorf("Expected gender to be 男, got %s", info.Gender)
		}
		if info.Type != NewForeignOrStateless {
			t.Errorf("Expected IDType to be NewForeignOrStateless, got %v", info.Type)
		}
	})
}

// Benchmark tests
func BenchmarkIsValid(b *testing.B) {
	for b.Loop() {
		IsValid("A123456789")
	}
}

func BenchmarkParse(b *testing.B) {
	validator := NewValidator(DefaultValidationOptions())
	for b.Loop() {
		validator.Parse("A123456789")
	}
}
