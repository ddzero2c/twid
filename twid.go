package twid

import (
	"errors"
	"regexp"
	"strconv"
)

// Type represents the type of identification number
type Type int

const (
	NationalID Type = iota
	OldResidentCertificate
	NewForeignOrStateless
	NewStatelessResident
	NewHKMacaoResident
	NewMainlandChinaResident
)

// String returns string representation of Type
func (t Type) String() string {
	switch t {
	case NationalID:
		return "身分證字號"
	case OldResidentCertificate:
		return "舊版居留證"
	case NewForeignOrStateless:
		return "外國人或無國籍"
	case NewStatelessResident:
		return "無戶籍國民"
	case NewHKMacaoResident:
		return "香港澳門居民"
	case NewMainlandChinaResident:
		return "大陸地區居民"
	default:
		return "未知類型"
	}
}

// ValidationOptions specifies which types of ID to validate
type ValidationOptions struct {
	NationalID               bool
	OldResidentCertificate   bool
	NewForeignOrStateless    bool
	NewStatelessResident     bool
	NewHKMacaoResident       bool
	NewMainlandChinaResident bool
}

// DefaultValidationOptions returns default validation options (all enabled)
func DefaultValidationOptions() ValidationOptions {
	return ValidationOptions{
		NationalID:               true,
		OldResidentCertificate:   true,
		NewForeignOrStateless:    true,
		NewStatelessResident:     true,
		NewHKMacaoResident:       true,
		NewMainlandChinaResident: true,
	}
}

type Gender int

const (
	Male Gender = iota
	Female
)

func (g Gender) String() string {
	switch g {
	case Male:
		return "男"
	case Female:
		return "女"
	default:
		return "未知性別"
	}
}

type Region byte

func (r Region) String() string {
	if name, exists := regionNames[r]; exists {
		return name
	}
	return "未知地區"
}

const (
	TaipeiCity       Region = 'A' // 台北市
	TaichungCity     Region = 'B' // 台中市
	KeelungCity      Region = 'C' // 基隆市
	TainanCity       Region = 'D' // 台南市
	KaohsiungCity    Region = 'E' // 高雄市
	NewTaipeiCity    Region = 'F' // 新北市
	YilanCounty      Region = 'G' // 宜蘭縣
	TaoyuanCity      Region = 'H' // 桃園市
	ChiayiCity       Region = 'I' // 嘉義市
	HsinchuCounty    Region = 'J' // 新竹縣
	MiaoliCounty     Region = 'K' // 苗栗縣
	TaichungCounty   Region = 'L' // 台中縣（已併入台中市）
	NantouCounty     Region = 'M' // 南投縣
	ChanghuaCounty   Region = 'N' // 彰化縣
	HsinchuCity      Region = 'O' // 新竹市
	YunlinCounty     Region = 'P' // 雲林縣
	ChiayiCounty     Region = 'Q' // 嘉義縣
	TainanCounty     Region = 'R' // 台南縣（已併入台南市）
	KaohsiungCounty  Region = 'S' // 高雄縣（已併入高雄市）
	PingtungCounty   Region = 'T' // 屏東縣
	HualienCounty    Region = 'U' // 花蓮縣
	TaitungCounty    Region = 'V' // 台東縣
	KinmenCounty     Region = 'W' // 金門縣
	PenghuCounty     Region = 'X' // 澎湖縣
	YangmingshanArea Region = 'Y' // 陽明山管理局（已停用）
	LienchiangCounty Region = 'Z' // 連江縣
)

// Pre-calculated region code values (first_digit * 1 + second_digit * 9)
var regionCodeValues = map[Region]int{
	TaipeiCity:       1,  // 10 -> 1*1 + 0*9 = 1
	TaichungCity:     10, // 11 -> 1*1 + 1*9 = 10
	KeelungCity:      19, // 12 -> 1*1 + 2*9 = 19
	TainanCity:       28, // 13 -> 1*1 + 3*9 = 28
	KaohsiungCity:    37, // 14 -> 1*1 + 4*9 = 37
	NewTaipeiCity:    46, // 15 -> 1*1 + 5*9 = 46
	YilanCounty:      55, // 16 -> 1*1 + 6*9 = 55
	TaoyuanCity:      64, // 17 -> 1*1 + 7*9 = 64
	ChiayiCity:       39, // 34 -> 3*1 + 4*9 = 39
	HsinchuCounty:    73, // 18 -> 1*1 + 8*9 = 73
	MiaoliCounty:     82, // 19 -> 1*1 + 9*9 = 82
	TaichungCounty:   2,  // 20 -> 2*1 + 0*9 = 2
	NantouCounty:     11, // 21 -> 2*1 + 1*9 = 11
	ChanghuaCounty:   20, // 22 -> 2*1 + 2*9 = 20
	HsinchuCity:      48, // 35 -> 3*1 + 5*9 = 48
	YunlinCounty:     29, // 23 -> 2*1 + 3*9 = 29
	ChiayiCounty:     38, // 24 -> 2*1 + 4*9 = 38
	TainanCounty:     47, // 25 -> 2*1 + 5*9 = 47
	KaohsiungCounty:  56, // 26 -> 2*1 + 6*9 = 56
	PingtungCounty:   65, // 27 -> 2*1 + 7*9 = 65
	HualienCounty:    74, // 28 -> 2*1 + 8*9 = 74
	TaitungCounty:    83, // 29 -> 2*1 + 9*9 = 83
	KinmenCounty:     21, // 32 -> 3*1 + 2*9 = 21
	PenghuCounty:     3,  // 30 -> 3*1 + 0*9 = 3
	YangmingshanArea: 12, // 31 -> 3*1 + 1*9 = 12
	LienchiangCounty: 30, // 33 -> 3*1 + 3*9 = 30
}

// Region names mapping
var regionNames = map[Region]string{
	TaipeiCity:       "台北市",
	TaichungCity:     "台中市",
	KeelungCity:      "基隆市",
	TainanCity:       "台南市",
	KaohsiungCity:    "高雄市",
	NewTaipeiCity:    "新北市",
	YilanCounty:      "宜蘭縣",
	TaoyuanCity:      "桃園市",
	ChiayiCity:       "嘉義市",
	HsinchuCounty:    "新竹縣",
	MiaoliCounty:     "苗栗縣",
	TaichungCounty:   "台中縣",
	NantouCounty:     "南投縣",
	ChanghuaCounty:   "彰化縣",
	HsinchuCity:      "新竹市",
	YunlinCounty:     "雲林縣",
	ChiayiCounty:     "嘉義縣",
	TainanCounty:     "台南縣",
	KaohsiungCounty:  "高雄縣",
	PingtungCounty:   "屏東縣",
	HualienCounty:    "花蓮縣",
	TaitungCounty:    "台東縣",
	KinmenCounty:     "金門縣",
	PenghuCounty:     "澎湖縣",
	YangmingshanArea: "陽明山",
	LienchiangCounty: "連江縣",
}

// Resident certificate number mapping for old format
var residentCertificateNumbers = map[Region]int{
	TaipeiCity:       0, // A
	TaichungCity:     1, // B
	KeelungCity:      2, // C
	TainanCity:       3, // D
	KaohsiungCity:    4, // E
	NewTaipeiCity:    5, // F
	YilanCounty:      6, // G
	TaoyuanCity:      7, // H
	ChiayiCity:       4, // I
	HsinchuCounty:    8, // J
	MiaoliCounty:     9, // K
	TaichungCounty:   0, // L
	NantouCounty:     1, // M
	ChanghuaCounty:   2, // N
	HsinchuCity:      5, // O
	YunlinCounty:     3, // P
	ChiayiCounty:     4, // Q
	TainanCounty:     5, // R
	KaohsiungCounty:  6, // S
	PingtungCounty:   7, // T
	HualienCounty:    8, // U
	TaitungCounty:    9, // V
	KinmenCounty:     2, // W
	PenghuCounty:     0, // X
	YangmingshanArea: 1, // Y
	LienchiangCounty: 3, // Z
}

// Info contains parsed information from Taiwan ID
type Info struct {
	Region      Region
	Gender      Gender
	IsForeigner bool
	Type        Type
	SerialNo    string
	Checksum    int
	IsValid     bool
}

// Validator handles Taiwan ID validation
type Validator struct {
	options ValidationOptions
}

// NewValidator creates a new validator with specified options
func NewValidator(options ValidationOptions) *Validator {
	return &Validator{options: options}
}

// Regular expressions for different ID types
var (
	nationalIDRegex               = regexp.MustCompile(`^[A-Z][12]\d{8}$`)
	oldResidentCertificateRegex   = regexp.MustCompile(`^[A-Z][A-D]\d{8}$`)
	newForeignOrStatelessRegex    = regexp.MustCompile(`^[A-Z][89][0-6]\d{7}$`)
	newStatelessResidentRegex     = regexp.MustCompile(`^[A-Z][89]7\d{7}$`)
	newHKMacaoResidentRegex       = regexp.MustCompile(`^[A-Z][89]8\d{7}$`)
	newMainlandChinaResidentRegex = regexp.MustCompile(`^[A-Z][89]9\d{7}$`)
)

// IsValid validates a Taiwan ID with default options
func IsValid(id string) bool {
	validator := NewValidator(DefaultValidationOptions())
	info, err := validator.Parse(id)
	return err == nil && info.IsValid
}

// Parse parses and validates a Taiwan ID
func (v *Validator) Parse(id string) (*Info, error) {
	if id == "" {
		return nil, errors.New("ID cannot be empty")
	}

	// Determine ID type and validate format
	idType, err := v.determineIDType(id)
	if err != nil {
		return nil, err
	}

	// Parse basic info
	info := &Info{
		Region:   Region(id[0]),
		Type:     idType,
		SerialNo: id[2:9],
	}

	// Parse checksum
	checksum, err := strconv.Atoi(string(id[9]))
	if err != nil {
		return nil, errors.New("invalid checksum digit")
	}
	info.Checksum = checksum

	// Parse gender and foreign status
	v.parseGenderAndStatus(id, info)

	// Validate checksum
	info.IsValid = v.validateChecksum(id)

	return info, nil
}

// determineIDType determines the type of ID and validates format
func (v *Validator) determineIDType(id string) (Type, error) {
	switch {
	case nationalIDRegex.MatchString(id) && v.options.NationalID:
		return NationalID, nil
	case oldResidentCertificateRegex.MatchString(id) && v.options.OldResidentCertificate:
		return OldResidentCertificate, nil
	case newForeignOrStatelessRegex.MatchString(id) && v.options.NewForeignOrStateless:
		return NewForeignOrStateless, nil
	case newStatelessResidentRegex.MatchString(id) && v.options.NewStatelessResident:
		return NewStatelessResident, nil
	case newHKMacaoResidentRegex.MatchString(id) && v.options.NewHKMacaoResident:
		return NewHKMacaoResident, nil
	case newMainlandChinaResidentRegex.MatchString(id) && v.options.NewMainlandChinaResident:
		return NewMainlandChinaResident, nil
	default:
		return -1, errors.New("invalid ID format or type not enabled")
	}
}

// parseGenderAndStatus parses gender and foreign status from ID
func (v *Validator) parseGenderAndStatus(id string, info *Info) {
	switch info.Type {
	case NationalID:
		info.IsForeigner = false
		if id[1] == '1' {
			info.Gender = Male
		} else {
			info.Gender = Female
		}
	case OldResidentCertificate:
		info.IsForeigner = true
		// For old format, gender is determined by second character (A-D)
		if id[1] <= 'B' {
			info.Gender = Male
		} else {
			info.Gender = Female
		}
	default:
		// New format resident certificates
		info.IsForeigner = true
		if id[1] == '8' {
			info.Gender = Male
		} else {
			info.Gender = Female
		}
	}
}

// validateChecksum validates the checksum using Taiwan ID algorithm
func (v *Validator) validateChecksum(id string) bool {
	// Get first digit value from pre-calculated table
	firstDigitValue, exists := regionCodeValues[Region(id[0])]
	if !exists {
		return false
	}

	// Get second digit value
	var secondDigitValue int
	if id[1] >= 'A' && id[1] <= 'Z' {
		// Old resident certificate format
		var exists bool
		secondDigitValue, exists = residentCertificateNumbers[Region(id[1])]
		if !exists {
			return false
		}
	} else {
		// National ID or new resident certificate format
		digit, err := strconv.Atoi(string(id[1]))
		if err != nil {
			return false
		}
		secondDigitValue = digit
	}

	// Calculate weighted sum
	coefficients := []int{1, 8, 7, 6, 5, 4, 3, 2, 1, 1}
	digits := []int{firstDigitValue, secondDigitValue}

	// Add remaining digits
	for i := 2; i < 10; i++ {
		digit, err := strconv.Atoi(string(id[i]))
		if err != nil {
			return false
		}
		digits = append(digits, digit)
	}

	// Calculate weighted sum
	sum := 0
	for i, digit := range digits {
		sum += digit * coefficients[i]
	}

	// Checksum is valid if sum is divisible by 10
	return sum%10 == 0
}
