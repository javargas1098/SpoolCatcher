package config


import (
"os"
"path/filepath"


"gopkg.in/yaml.v3"
)


type Server struct {
ListenAddr string `yaml:"listen_addr"`
UIAddr string `yaml:"ui_addr"`
MaxConcurrentJobs int `yaml:"max_concurrent_jobs"`
SaveRaw bool `yaml:"save_raw"`
OCRFallback bool `yaml:"ocr_fallback"`
}


type Paths struct {
Base string `yaml:"base"`
Data string `yaml:"data"`
Logs string `yaml:"logs"`
Bin string `yaml:"bin"`
}


type Converters struct {
PDF struct { Prefer string `yaml:"prefer"` } `yaml:"pdf"`
PS struct { Prefer string `yaml:"prefer"` } `yaml:"ps"`
PCL struct { Prefer string `yaml:"prefer"` } `yaml:"pcl"`
}


type Config struct {
Server Server `yaml:"server"`
Paths Paths `yaml:"paths"`
Converters Converters `yaml:"converters"`
}


func Load(path string) (*Config, error) {
b, err := os.ReadFile(path)
if err != nil { return nil, err }
var c Config
if err := yaml.Unmarshal(b, &c); err != nil { return nil, err }
if c.Paths.Base == "" { c.Paths.Base = "." }
if c.Paths.Data == "" { c.Paths.Data = "data" }
if c.Paths.Logs == "" { c.Paths.Logs = "logs" }
c.Paths.Base, _ = filepath.Abs(c.Paths.Base)
return &c, nil
}