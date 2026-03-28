# Compiling 
1. Clone the repo
2. Make sure you have a recentish version of Go installed
3. run `go mod tidy`
4. run `go build -o tarz`
5. Install that to your bin directory
6. Use `tarz --help` for detail or run `tarz interactive` for an interactive zipping/tarring session.

# Features
- create and extract tarfiles or .tar.gz/.tgz files from any directory (currently only supports files, folders, hardlinks and softlinks).
- retrieve info about tar and zipped files
- append to the end of uncompressed tarfiles
- 'tarz diff' to compare between two archives
- 'tarz cat' for terminal sorcery with your archive
- split (and automatically re-join) archive into numbered chunks
- watch folders and create new archives 
- interactive config editor so the text doesn't disappear into your colorful terminal background
