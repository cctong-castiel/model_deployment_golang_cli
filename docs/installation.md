# dsia-cli Installation

You can use dsia-cli login dev asia by putting the executable on your PATH. You do
not need the ./bin/ prefix once the shell can find the binary by name.

### Option 1: Add the repo’s bin/ to PATH (good for this project)

Build once:
```
go build -o bin/dsia-cli ./cmd/dsia-cli
```
Then add the repo’s bin/ directory to PATH. In ~/.bashrc or ~/.zshrc:
```
export PATH="/home/castieltong/dev/projects/dsia/dsia_cli_deployment/bin:$PATH"
```
Reload the shell:
```
source ~/.bashrc   # or source ~/.zshrc
```
Then run:
```
cd /home/castieltong/dev/projects/dsia/dsia_cli_deployment
dsia-cli login dev asia
```

### Option 2: Install to a user-wide bin directory (good for sharing one binary)

Copy or symlink the built binary to a folder that’s already on PATH:
```
mkdir -p ~/.local/bin
cp bin/dsia-cli ~/.local/bin/dsia-cli
chmod +x ~/.local/bin/dsia-cli
```
Ensure ~/.local/bin is on PATH (often already is on Linux):
```
export PATH="$HOME/.local/bin:$PATH"
```
Then anywhere:
```
cd /path/to/dsia_cli_deployment
dsia-cli login dev asia
```

### Option 3: go install (requires Go on that machine)
```
go install ./cmd/dsia-cli
export PATH="$(go env GOPATH)/bin:$PATH"
```
This also gives you dsia-cli without ./bin/, but end users still need Go to install this way.