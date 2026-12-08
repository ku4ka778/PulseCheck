package config

import (
    "os"
    "time"
    "fmt"
    "strings"
    "errors"
)

type Config struct {
    HTTPAddr string
    ReadTimeout time.Duration
    WriteTimeout   time.Duration
    IdleTimeout    time.Duration
    ShutdownTimeout time.Duration
}

func (c Config) Validate() error {
    var errs []error

    if strings.TrimSpace(c.HTTPAddr) == "" {
        errs = append(errs, fmt.Errorf(
            "PULSECHECK_HTTP_ADDR cannot be empty",
        ))
    }
    if c.ReadTimeout <= 0 {
        errs = append(errs, fmt.Errorf(
            "PULSECHECK_READ_TIMEOUT must be greater than zero",
        ))
    }

    if c.WriteTimeout <= 0 {
        errs = append(errs, fmt.Errorf(
            "PULSECHECK_WRITE_TIMEOUT must be greater than zero",
        ))
    }

    if c.IdleTimeout <= 0 {
        errs = append(errs, fmt.Errorf(
            "PULSECHECK_IDLE_TIMEOUT must be greater than zero",
        ))
    }

    if c.ShutdownTimeout <= 0 {
        errs = append(errs, fmt.Errorf(
            "PULSECHECK_SHUTDOWN_TIMEOUT must be greater than zero",
        ))
    }
 
    return errors.Join(errs...)
}

func Load() (Config, error) {
    cfg := Config{
        HTTPAddr: ":8080",
        ReadTimeout: 5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout: 60 * time.Second,
        ShutdownTimeout: 10 * time.Second,       
    }

    value, exists := os.LookupEnv("PULSECHECK_HTTP_ADDR")
    if exists {
        value = strings.TrimSpace(value)
        cfg.HTTPAddr = value
    }
        
    value, exists = os.LookupEnv("PULSECHECK_READ_TIMEOUT")
    if exists {
        d, err := time.ParseDuration(value)
        if err != nil {
            return Config{}, fmt.Errorf("PULSECHECK_READ_TIMEOUT error: %w", err)
        }
        cfg.ReadTimeout = d
    }

    value, exists = os.LookupEnv("PULSECHECK_WRITE_TIMEOUT")
    if exists {
        d, err := time.ParseDuration(value)
        if err != nil {
            return Config{}, fmt.Errorf("PULSECHECK_WRITE_TIMEOUT error: %w", err)
        }
        cfg.WriteTimeout = d
    }

    value, exists = os.LookupEnv("PULSECHECK_IDLE_TIMEOUT")
    if exists {
        d, err := time.ParseDuration(value)
        if err != nil {
            return Config{}, fmt.Errorf("PULSECHECK_IDLE_TIMEOUT error: %w", err)
        }
        cfg.IdleTimeout = d
    }

    value, exists = os.LookupEnv("PULSECHECK_SHUTDOWN_TIMEOUT")
    if exists {
        d, err := time.ParseDuration(value)
        if err != nil {
            return Config{}, fmt.Errorf("PULSECHECK_SHUTDOWN_TIMEOUT error: %w", err)
        }
        cfg.ShutdownTimeout = d
    }

    if err := cfg.Validate(); err != nil {
        return Config{}, err
    }
    
    return cfg, nil
}
