# Blsys
blsys is a tool to simplify writing Bash scripts, especially those dealing with project building and setup on Linux. <br>
blsys is designed so that Bash scripts do not depend on external binaries such as:
- basename
- whoami
- chmod
- rm
- cat
- and so on.

blsys aims for the idea that "build scripts should be raw and not need many binaries to run." <br>
With blsys, dependencies are at least limited to blsys itself for basic to intermediate tasks.

## Usage
blsys provides command-line options for code generation, I/O, file system operations, and more. <br>
For example:
```bash
blsys --copy --type dir --source mypath --dest mydest
blsys --remove mypath
blsys --fsclear --type file --target mydest
blsys --platform
blsys --codegen 'iofs/chmod'
blsys --tmpdir
blsys --optdir
blsys --runcmd 'gcc -O3 -flto -s mytool.c -o mytool' --print 'Build mytool' --no-suppress
blsys --geteuid
blsys --install --mode 'direct' --packages 'python3-requests::python-requests::requests::@pip(requests>=2)' --backend 'pip = "pip install --upgrade --break-system-packages {}"'
```

Even though it has command-line options, it can be installed directly with:
```bash
# NOTE: requires sudo if euid > 0

curl -sfL "https://raw.githubusercontent.com/SenzdettaCore/blsys/main/.artifact/prebuild/blsys-$(uname -o | tr '[:upper:]' '[:lower:]' | cut -d/ -f2-)-$(uname -m | tr '[:upper:]' '[:lower:]')" -o "${PREFIX:-/usr}/bin/blsys"
chmod 0755 "${PREFIX:-/usr}/bin/blsys"

# or via go if your OS and arch are not supported
GOPROXY='direct' GOBIN="${PREFIX:-/usr}/bin" go install -ldflags='-s -w' -trimpath 'github.com/SenzdettaCore/blsys@latest'

# NOTE: the syntax above does not work in shells other than bash, wrap it with:
bash -c "# code above"
```

Ideally, blsys is used as a build system—and that's the reason I built it. <br>
To use it in your project, simply run:
```bash
cd to/my/project
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/install.sh' -o install.sh
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/uninstall.sh' -o uninstall.sh
mkdir -p .blsys
touch .blsys/install.sh # where you write how to build your app
touch .blsys/uninstall.sh # where you write how to remove your app
```

Or with [gitflow](https://github.com/SenzdettaCore/gitflow). <br>
To set it up:
```bash
cd to/my/project
mkdir -p .action
touch .action/checkout.gpc
# populate checkout.gpc with this to fetch install.sh and uninstall.sh via gitflow
cat >> .action/checkout.gpc << 'EOF'
checkout: {
    'ruby/blsys' -> 'blsys.rb'
}
EOF
# NOTE: requires ruby to be installed.
```

Then run:
```bash
# make sure the 'project' repo is inside to/you/project, and make sure it is loaded by gitflow.

gitflow --init to/you/project
gitflow --runaction to/you/
```

However, that requires `to/you/project/.gprofile.txt`, `to/you/.gpconfig/`, and add `to/you/.gpignore.txt` if you want to ignore a certain repo. <br>
So this approach is better suited if you also use the gitflow ecosystem.

## Pros vs Cons
### Manual (curl)
Pro: The manual approach via curl is fairly easy and doesn't require specific tools like gitflow. <br>
Con: `install.sh` and `uninstall.sh` are not automatically updated.

### GitFlow (ruby)
Pro: `install.sh` and `uninstall.sh` will be automatically updated on push or via `--runaction`. <br>
Con: Requires Ruby and gitflow to be installed.

## Info
The `.blsys/install.sh` and `.blsys/uninstall.sh` files must be functions. <br>
These functions will be automatically called by `install.sh` and `uninstall.sh` at the root of the project (from running the curl commands earlier). <br>
Your users won't need to download blsys manually—the `install.sh` and `uninstall.sh` scripts at the root will download it automatically. Users just follow the usual install flow:
```bash
git clone https://git/dev/repo
bash repo/install.sh # <options...>
# blsys will be automatically downloaded to the user's system
```

### Example `.blsys/install.sh`
```bash
function blsys::install() {
    # instructions to build your app
}; readonly -f blsys::install
```

### Example `.blsys/uninstall.sh`
```bash
function blsys::uninstall() {
    # instructions to remove your app
}; readonly -f blsys::uninstall
```

### install.sh template
```bash
function blsys::install() {
    import "(
        universe
    )"

    while [[ ${#} -gt 0 ]]; do 
        case "${1}" in
            '--home') args::takevalue 'HOME' "${@}"; shift ;;
        esac
        shift
    done

    format::argsfmt --print-init
    format::argsfmt '--home' "${HOME}"
    format::argsfmt --print-endline

    package::finsdep
    path::ensure_path
    app::automove_app

    ### specific instructions to build your app here...

    iofs::chmod "(
        0755|${__app_path__}/${__appname__}
    )"

    iofs::makelink "(
        default|${__app_path__}/${__appname__} -> ${__bindir__}/${__appname__}
    )"

    system::cmdcheck "${__appname__}"
    trap - ERR EXIT
}; readonly -f blsys::install
```

### uninstall.sh template
```bash
function blsys::uninstall() {
    import "(
        universe
    )"

    while [[ ${#} -gt 0 ]]; do 
        case "${1}" in
            '--home') args::takevalue 'HOME' "${@}"; shift ;;
        esac
        shift
    done

    format::argsfmt --print-init
    format::argsfmt '--home' "${HOME}"
    format::argsfmt --print-endline

    command blsys --remove "${__bindir__}/${__appname__}"
    command blsys --remove "${__root__}"

    ### specific instructions to remove your app here...

    trap - ERR EXIT
}; readonly -f blsys::uninstall
```

For examples of `.blsys/install.sh` and `.blsys/uninstall.sh`, you can check out the repos at [github.com/Senzdetta/](https://github.com/Senzdetta/).

## NOTE
Ideally, the user's Bash version should be above 4.x, though blsys doesn't reject lower versions and still tries to maintain compatibility—though minor quirks in certain behaviors/flows are possible. <br>
As for macOS/Darwin, I don't really know much about that; blsys only targets Linux and Android and is confirmed to work there, since I also use it as the build system for my own apps.

## --codegen
`--codegen` is where it all starts. <br>
Writing its full documentation here would be way too long. <br>
You can open <code>https://raw.githubusercontent.com/SenzdettaCore/blsys/main/module/codegen/scripts/CATEGORY/NAME.md</code>. <br>
For example: [format/argsfmt](https://raw.githubusercontent.com/SenzdettaCore/blsys/main/module/codegen/scripts/format/argsfmt.md). <br>
If that's too much trouble, you can open `module/codegen/scripts/` directly in this repo and browse the `.md` files.

## Demo
I know reading is boring, so check these out: <br>
[Manual Setup Demo](.artifact/video/manual.mp4) <br>
[Gitflow Setup Demo](.artifact/video/gitflow.mp4)