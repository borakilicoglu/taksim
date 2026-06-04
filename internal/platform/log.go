package platform

import (
	"encoding/json"
	"fmt"
	"time"
)

type LogFields map[string]any

func Log(level string, message string, fields LogFields) {
	if fields == nil {
		fields = LogFields{}
	}
	fields["timestamp"] = time.Now().UTC().Format(time.RFC3339Nano)
	fields["level"] = level
	fields["message"] = message

	payload, err := json.Marshal(fields)
	if err != nil {
		fmt.Printf(`{"level":"error","message":"failed to marshal log","error":%q}`+"\n", err.Error())
		return
	}
	fmt.Println(string(payload))
}
