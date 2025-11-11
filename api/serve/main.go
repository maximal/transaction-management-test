package main

func main() {
	parseFlags()
	parseEnv()
	connectDatabase()
	defer closeDatabase()
	serve()
}
