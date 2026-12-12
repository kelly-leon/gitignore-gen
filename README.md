# gitignore-gen

Instantly generate a perfect `.gitignore` file based on your project's tech stack. Zero config, blazing fast.

## Why use this?
Forgot to add a `.gitignore` before running `npm install`?
Tired of copying and pasting boilerplate?

Just run `gitignore-gen`. It scans your folder, detects if you are using Node, Python, Go, or Rust, and generates a beautiful, combined `.gitignore` file with OS and IDE ignores included.

## Quick Start (No Install Required)
Run this inside any messy folder to instantly clean it up:
    
    go run github.com/kelly-leon/gitignore-gen@latest --force

## Install
    go install github.com/kelly-leon/gitignore-gen@latest


## Usage
    gitignore-gen           # Generates .gitignore
    gitignore-gen --force   # Overwrites existing
    gitignore-gen --dry-run # Preview output
