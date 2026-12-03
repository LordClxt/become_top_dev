module lab

go 1.23

require (
	example.com/add v1.0.1
	example.com/add/v2 v2.0.0
)

replace (
	example.com/add => ./add
	example.com/add/v2 => ./add/v2
)
