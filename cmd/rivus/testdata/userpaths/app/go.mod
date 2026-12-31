module example.com/app

go 1.27

require (
	example.com/tele v0.0.0
	github.com/go-playground/validator/v10 v10.30.6
)

replace (
	example.com/tele => ./dep/tele
	github.com/go-playground/validator/v10 => ./dep/validator
)
