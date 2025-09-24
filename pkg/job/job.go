package job

import (
"time"
)


type Metadata struct {
ID string `json:"id"`
User string `json:"user"`
Host string `json:"host"`
Size int64 `json:"size"`
Format string `json:"format"`
CreatedAt time.Time `json:"created_at"`
Filename string `json:"filename"`
}