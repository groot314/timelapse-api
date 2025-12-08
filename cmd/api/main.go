package main

func main() {

	app := application{
		config: config{
			addr: ":8080",
		},
	}

	routes := app.Routes()
	app.Start(routes)
}
