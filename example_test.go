package validator_test

import (
	"fmt"

	validator "github.com/ashrafAli23/nestgo-validator"
)

type CreateUserDTO struct {
	Name  string `json:"name"  validate:"required,min=2"  message:"required=Name is required,min=Name must be at least 2 characters"`
	Email string `json:"email" validate:"required,email"  message:"email=Must be a valid email address"`
	Age   int    `json:"age"   validate:"gte=18,lte=120"`
}

func ExampleValidate() {
	dto := &CreateUserDTO{Name: "", Email: "bad", Age: 10}

	err := validator.Validate(dto)
	if err != nil {
		ve := err.(*validator.ValidationError)
		for _, fe := range ve.Errors {
			fmt.Printf("%s [%s]: %s\n", fe.Field, fe.Rule, fe.Message)
		}
	}
	// Output:
	// name [required]: Name is required
	// email [email]: Must be a valid email address
	// age [gte]: Age must be greater than or equal to 18
}

func ExampleValidate_success() {
	dto := &CreateUserDTO{Name: "Alice", Email: "alice@example.com", Age: 25}

	err := validator.Validate(dto)
	fmt.Println("error:", err)
	// Output: error: <nil>
}

func ExampleNew() {
	// Create a standalone validator instance (not the global one).
	v := validator.New()

	dto := &CreateUserDTO{Name: "Al", Email: "al@test.com", Age: 30}
	err := v.Validate(dto)
	fmt.Println("error:", err)
	// Output: error: <nil>
}

func ExampleValidator_RegisterMessage() {
	v := validator.New()

	// Override the default message for the "required" rule globally.
	v.RegisterMessage("required", "this field cannot be empty")

	type SimpleDTO struct {
		Title string `json:"title" validate:"required"`
	}

	err := v.Validate(&SimpleDTO{})
	if err != nil {
		ve := err.(*validator.ValidationError)
		fmt.Println(ve.Errors[0].Message)
	}
	// Output: this field cannot be empty
}

type SignupDTO struct {
	Name  string `json:"name"  transform:"trim,title"`
	Email string `json:"email" transform:"trim,lowercase"`
	Role  string `json:"role"  transform:"default=user"`
}

func ExampleTransform() {
	dto := &SignupDTO{
		Name:  "  john doe  ",
		Email: "  JOHN@GMAIL.COM  ",
	}

	_ = validator.Transform(dto)
	fmt.Printf("Name: %q\n", dto.Name)
	fmt.Printf("Email: %q\n", dto.Email)
	fmt.Printf("Role: %q\n", dto.Role)
	// Output:
	// Name: "John Doe"
	// Email: "john@gmail.com"
	// Role: "user"
}

func ExampleTransform_chain() {
	type ProfileDTO struct {
		Username string `json:"username" transform:"trim,lowercase"`
		Bio      string `json:"bio"      transform:"trim"`
	}

	dto := &ProfileDTO{
		Username: "  MyUser  ",
		Bio:      "   Hello World   ",
	}

	_ = validator.Transform(dto)
	fmt.Printf("Username: %q\n", dto.Username)
	fmt.Printf("Bio: %q\n", dto.Bio)
	// Output:
	// Username: "myuser"
	// Bio: "Hello World"
}

func ExampleRegisterTransform() {
	// Register a custom "mask" transform that hides the middle of a string.
	validator.RegisterTransform("mask", func(value interface{}, param string) (interface{}, error) {
		s, ok := value.(string)
		if !ok || len(s) < 4 {
			return value, nil
		}
		return s[:2] + "****" + s[len(s)-2:], nil
	})

	type CardDTO struct {
		Number string `json:"number" transform:"mask"`
	}

	dto := &CardDTO{Number: "4111111111111111"}
	_ = validator.Transform(dto)
	fmt.Println(dto.Number)
	// Output: 41****11
}

func ExampleValidationError_FieldErrors() {
	dto := &CreateUserDTO{Name: "", Email: "bad", Age: 10}

	err := validator.Validate(dto)
	if err != nil {
		ve := err.(*validator.ValidationError)

		// Get errors for a specific field.
		nameErrors := ve.FieldErrors("name")
		fmt.Printf("name has %d error(s)\n", len(nameErrors))
		fmt.Println(nameErrors[0].Message)
	}
	// Output:
	// name has 1 error(s)
	// Name is required
}

func ExampleValidationError_HasErrors() {
	dto := &CreateUserDTO{Name: "Alice", Email: "alice@test.com", Age: 25}

	err := validator.Validate(dto)
	fmt.Println("has errors:", err != nil)
	// Output: has errors: false
}

func ExampleSetGlobal() {
	// Replace the global validator with a custom one.
	v := validator.New()
	v.RegisterMessage("required", "cannot be blank")
	validator.SetGlobal(v)

	type ItemDTO struct {
		Name string `json:"name" validate:"required"`
	}

	err := validator.Validate(&ItemDTO{})
	if err != nil {
		ve := err.(*validator.ValidationError)
		fmt.Println(ve.Errors[0].Message)
	}

	// Reset global for other tests
	validator.SetGlobal(validator.New())
	// Output: cannot be blank
}
