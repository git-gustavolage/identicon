package main

import "flag"

type Config struct {
    Output string
    Quiet  bool
    Save  bool
}

func ParseFlags() Config {
    cfg := Config{}

    flag.StringVar(&cfg.Output, "o", "./", "Output directory")
    flag.StringVar(&cfg.Output, "output", "./", "Output directory")

    flag.BoolVar(&cfg.Quiet, "q", false, "Quiet mode")
    flag.BoolVar(&cfg.Quiet, "quiet", false, "Quiet mode")

    flag.BoolVar(&cfg.Save, "s", false, "Save image as PNG")
    flag.BoolVar(&cfg.Save, "save", false, "Save image as PNG")

    flag.Parse()

    return cfg
}
