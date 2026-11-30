package domain

type Sex int

const (
	SexUnknown Sex = iota
	SexFemale
	SexMale
)

func ValidateGender(gender string) (Sex, error) {
	switch gender {
	case "female":
		return SexFemale, nil
	case "male":
		return SexMale, nil
	default:
		return SexUnknown, nil
	}
}
