package fail

import "log"

func FailOnError(error error, message string) {
	if error != nil {
		log.Panicf("%s: %s", message, error)
	}
}
