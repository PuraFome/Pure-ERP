package fiscal

// IsValidCNPJ validates the 14-character CNPJ, including both check digits.
// The first twelve characters may be uppercase letters or digits; the check
// digits remain numeric. Input is expected to be normalized without punctuation.
func IsValidCNPJ(value string) bool {
	if len(value) != 14 {
		return false
	}
	for i := 0; i < 12; i++ {
		c := value[i]
		if !isASCIIUpperOrDigit(c) {
			return false
		}
	}
	if value[12] < '0' || value[12] > '9' || value[13] < '0' || value[13] > '9' {
		return false
	}
	if allSame(value[:12]) {
		return false
	}
	first := cnpjCheckDigit(value[:12])
	second := cnpjCheckDigit(value[:12] + string(first))
	return value[12] == first && value[13] == second
}

func isASCIIUpperOrDigit(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'A' && value <= 'Z'
}

func allSame(value string) bool {
	for i := 1; i < len(value); i++ {
		if value[i] != value[0] {
			return false
		}
	}
	return true
}

func cnpjCheckDigit(value string) byte {
	sum, weight := 0, 2
	for i := len(value) - 1; i >= 0; i-- {
		sum += (int(value[i]) - 48) * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	remainder := sum % 11
	if remainder < 2 {
		return '0'
	}
	return byte('0' + 11 - remainder)
}
