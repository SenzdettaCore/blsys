# BLSYS
**BLSYS** is a CLI tool that makes writing Bash-based install and uninstall scripts easier and shorter.

## Purpose
BLSYS exists so your Bash scripts don't have to depend on the system's built-in *binaries*, which often behave differently from one environment to another. <br>
BLSYS wraps a bunch of common needs into consistent CLI commands, from I/O, *filesystem*, and *path* stuff to *code generators*, HTTP *fetch*, and other abstractions. <br>
On top of that, BLSYS has a `--codegen` feature that spits out Bash snippets you can *source*, giving you a DSL-like syntax that makes writing scripts easier and faster.

## How to Use BLSYS
There are two ways to look at it: <br>
as a **developer** building a project, and as a **user** installing that project.

---

### 1. As a Developer (Integrating BLSYS into Your Project)
If you want to use BLSYS as the *installer*/*uninstaller* for your project, follow these steps:

#### Step 1: Install `blsys` on Your Machine for Testing
Run one of the methods below:
```bash
# Via prebuilt release
bash -ci '
    sd=""
    [[ "${EUID}" -ne 0 && ! -d "/storage/emulated/0/Android/data" ]] && sd="sudo"
    ${sd} curl -sfL "https://github.com/SenzdettaCore/blsys/releases/download/latest/blsys-$(uname -o | tr "[:upper:]" "[:lower:]" | cut -d/ -f2-)-$(uname -m | tr "[:upper:]" "[:lower:]")" -o "${PREFIX:-/usr}/bin/blsys"
    ${sd} chmod 0755 "${PREFIX:-/usr}/bin/blsys"
'

# Via manual build
bash -ci '
    sd=""
    [[ "${EUID}" -ne 0 && ! -d "/storage/emulated/0/Android/data" ]] && sd="sudo"
    git clone "https://github.com/SenzdettaCore/blsys"
    ${sd} bash blsys/install.sh
'

## WARNING: Installing via 'go install' is not recommended.

# Optional:
# rm -rfv blsys

# Validate the installation
blsys --help
```

#### Step 2: Grab `install.sh` and `uninstall.sh` Into Your Project *Root*
Go to your project's *root* directory and run:
```bash
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/install.sh' -o install.sh
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/uninstall.sh' -o uninstall.sh
mkdir -p .blsys
touch .blsys/install.sh
touch .blsys/uninstall.sh
touch manifest.meta
touch packages.bspec

# Or with blsys
blsys --fhttp 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/install.sh' --output install.sh
blsys --fhttp 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/uninstall.sh' --output uninstall.sh
blsys --create --type dir --target .blsys
blsys --create --type file --target .blsys/install.sh
blsys --create --type file --target .blsys/uninstall.sh
blsys --create --type file --target manifest.meta
blsys --create --type file --target packages.bspec
```

> **Note:** Remember to regularly update `install.sh` and `uninstall.sh` located in the root directory using either `curl` or `blsys --fhttp` to ensure they remain up to date.

<!--
Alternatively, if you are using [Miko](https://github.com/Senzdetta/Miko), you can configure this action to perform an automatic update whenever you push changes. <br>
Add the following to your `.mikoaction/checkout.gpc` file:
```meta
checkout: {
    // add this
    'raw.githubusercontent.com/SenzdettaCore/blsys/main/mikoactions/ruby/blsys.rb' -> '.mikoaction/blsys.rb'
}
```
-->

Next, put your app's install/build logic in `.blsys/install.sh`:
```bash
function blsys::install() {
    # Available symbols:
        # import (function)
        # $__root__ (variable, value = <rootdir>)
        # $__manifest__ (variable, value = <rootdir>/manifest.meta)
        # $__bspec__ (variable, value = <rootdir>/packages.bspec)
        # $__initcaller_state__ (variable, value = install)

    # Your install logic goes here
}; readonly -f blsys::install
```

And put your app's removal logic in `.blsys/uninstall.sh`:
```bash
function blsys::uninstall() {
    # Available symbols:
        # import (function)
        # $__root__ (variable, value = <rootdir>)
        # $__manifest__ (variable, value = <rootdir>/manifest.meta)
        # $__bspec__ (variable, value = <rootdir>/packages.bspec)
        # $__initcaller_state__ (variable, value = uninstall)

    # Your uninstall logic goes here
}; readonly -f blsys::uninstall
```

Both functions get *sourced* and called automatically by BLSYS. <br>
As a *developer*, you only need to worry about the files inside `.blsys/*`. <br>
No need to touch `install.sh` or `uninstall.sh` in the *root*, since all they do is *bootstrap* BLSYS onto the user's machine and then run your logic.

#### Early Warning: The `app/automove_app` Module
When using `--codegen` or importing modules like this:
```bash
import '(
    imod:universe
)'
```

There's one pretty dangerous module you should watch out for: **`app/automove_app`**:
```bash
import '(
    imod:app/automove_app
)'

app::automove_app # Understand the flow and its impact before running this
```

> **Heads up:** Running `app::automove_app` will **move** (*move*, not copy) your project's *root* directory to `--optdir`. <br>
> This can wreck your working directory or project if you don't understand how it works or aren't careful.

All of BLSYS's built-in modules are tailored to the developer's own project workflow and won't always fit other people's projects. <br>
So it's highly recommended to use a custom `import` pointing to your own code:
```bash
import '(
    xmod:/absolute/to/your/blsyscode/my_automove_app
    # or
    netmod:raw.githubusercontent.com/YOU/REPO/blsyscode/my_automove_app
)'
```

##### Extra Info About `import`
`import` can be written explicitly in the following formats:
```bash
import '(
    # Implicitly grabs a built-in module
    module/example

    # Explicitly grabs a built-in module
    imod:module/example

    # Grab from an absolute path (local / disk)
    xmod:/absolute/to/my/module/example

    # Grab from the internet / direct file URL
    netmod:domain.com/direct/example
)'
```

<!-- coming soon
You can open the `module/core/codegen/docs/` directory or with `blsys --codegen <mod> --readdocs` to read the full documentation for each built-in module.
-->

Then, list your app's dependencies in `packages.bspec`. <br>
This file is where you install your packages, and it accepts regular Bash syntax such as loops, conditionals, variables, functions, and so on.

Example:
```bash
# Available symbol:
    # $__depmode__ (variable, value = install)

import '(
    imod:runtime/strictmode
    imod:path/pathvar
    imod:system/cmdcheck
)'

install 'libcurl-dev::curl-dev::curl-devel::libcurl4-openssl-dev::libcurl'
install 'libssl-dev::openssl-dev::openssl-devel::openssl::-'

if [[ "$(command blsys --platform)" == 'android' ]]; then
    install 'adb-tools'
    install 'termux-api'
elif [[ "$(command blsys --platform)" == 'linux' ]]; then
    install 'adb'
    install 'fastboot'
fi

install 'exa::eza::- -> eza'
install 'python3-pip::python-pip::pip'
install 'python3-requests::python-requests::@pip(requests>=2)::-' --backend "(pip = 'pip install \"{}\"')"

if [[ "$(command blsys --arch)" == 'x86_64' ]]; then
    install 'make'
    install 'git'

    libc="$(command blsys --libtype)"
    if [[ "${libc}" == 'gnu' ]]; then
        install '@git(ME/mylib_x86_64_gnulibc)::-' --backend '(git = blsys --gitclone github.com/{}.git --exec "make install")'
    fi

    if [[ "${libc}" == 'musl' ]]; then
        install '@git(ME/mylib_x86_64_musllibc)::-' --backend '(git = blsys --gitclone github.com/{}.git --exec "make install")'
    fi
fi

install 'golang::golang-go::go'
install '@pip(something_error)::@go(SenzdettaCore/blsys) -> blsys2' --backend '(pip = pip install "{}")::(go = blsys --goinstall "github.com/{}@latest")'

if [[ "$(command blsys --libtype --ostype --osrelease)" == 'kali' ]]; then
    install 'metasploit-framework::metasploit'
    install 'paramspider'
    install 'thc-hydra::hydra -> hydra'
fi
```

#### Syntax Breakdown
**1. Basic**
```bash
install 'src1'
```

Installs `src1` using the distro/OS's built-in package manager.

**2. Chaining**
```bash
install 'src1::src2::src3'
```

Tries to install `src1`, and if that fails, moves on to `src2`, then `src3`. <br>
As soon as one succeeds (exit 0), it stops there. <br>
For example, if `src2` succeeds, `src3` is never attempted. <br>
You can chain as many as you want.

**3. Sentinel**
```bash
install 'src1::src2::src3::-'
```

Going back to point 2: if every package fails, the last exit code is non-zero (`rc > 0`), which may crash your script. <br>
Just add `::-` at the end to keep the final exit code at 0 even when all packages fail. <br>
Great for optional packages, or ones that are fine to skip.

**4. Symlink**
```bash
install 'src1 -> dest1'
```

The `->` syntax creates a symlink. <br>
For example, if `src1` lives at `/usr/bin/src1`, it gets symlinked to `/usr/bin/dest1`. <br>
Handy when you need one specific command/binary name, but the name differs across distros/OSes. <br>
It may not work properly if the package doesn't install itself into a standard `$PATH`.

> **Heads up:** Be careful, this can **overwrite** another binary if the destination name already exists.

**5. Backend**
```bash
install '@name(src1)' --backend '(name = cmd {})'
```

Sometimes you need an external package that isn't in the built-in package manager. <br>
Use a custom backend for that. <br>
The format is `(name = cmd {})`:
- `name` is the backend name you use in `install '@name()'`
- `cmd` is the command to run
- `{}` is the placeholder for the package name

Example:
```bash
install '@pip(requests>=2)' --backend "(pip = pip install '{}')"
```

What actually runs is:
```bash
pip install 'requests>=2'
```

`--backend` can also be chained with `::`:
```bash
install '@bk1(src1)::@bk2(src2)' --backend '(bk1 = mycmd_1 {})::(bk2 = mycmd_2 {})'
```

No limit on how many you chain.

> **Warning: `go install` and `git clone`** <br>
> It's strongly recommended to use `blsys --goinstall` and `blsys --gitclone <remote> --exec <cmd>` instead of plain `go install` and `git clone`. <br>
> The reason is point 4: binaries from `go install` usually land in `~/go/bin` (not a standard `$PATH`), which can make the `->` syntax fail. <br>
> Same with `git clone`: if the cloned package doesn't install itself into a standard `$PATH`, it fails too.
>
> `blsys --goinstall <remote>` makes sure the resulting binary always ends up in `/usr/bin` or your OS's bin path. <br>
> `blsys --gitclone <remote> --exec <cmd>` is just an abstraction, so there's no guarantee about where things get installed.

And lastly, fill in `manifest.meta` with syntax like this (example):
```meta
# comment
// comment

appname: "your_apps_name_lower"
appsource: "your_apps_entry"
# retrieve with, 'config::getmanifest appname'

platform: [
    "supported_platform",
    "other_supported_platform",
    # example:
    # "linux",
    # "android",
]
# 'platform' is read automatically, no need to fetch it manually

group iargs: {
    # optional install.sh flag example
    # cflags: "-O3 -flto -s"
    # retrieve with, 'config::getmanifest iargs.cflags'
}

group uargs: {
    # optional uninstall.sh flag example
    # rmbinary: "/usr/bin/rm"
    # retrieve with, 'config::getmanifest uargs.rmbinary'
}
```

Or if you're unsure about using `config::getmanifest` (a built-in module), you can use `blsys --manifest manifest.meta --get [<group>.]<key>`.

> **Example implementation:** Check out the repos at [Senzdetta](https://github.com/Senzdetta/) for projects that use BLSYS.

---

### 2. As a User (Installing an App That Uses BLSYS)
If you just want to install an app that already uses BLSYS, no complicated setup needed, just run:
```bash
git clone https://github.com/dev/repo.git
bash repo/install.sh # <extra options if available...>
```

BLSYS will install itself automatically if it's not there yet, and the app setup will run on its own. <br>
Basically: **just use it / ready to go**.

---

## Extra Info
* **Bash version:** BLSYS doesn't flat-out reject Bash versions `<= 4.4`, but it's strongly recommended to use something newer than that.

---

## Git History Warning
This repository is periodically cleaned up—including Git object pruning, commit history rewrites, and force pushes.

### Potential Impacts
- **Commit Hash (SHA) Changes:** Old commit hashes may change or become unavailable after history cleanup and garbage collection.
- **Diverged Branches:** Previously cloned local branches may diverge from the remote, causing conflicts when running `git pull`.

### Recommendations for Users & Scripts
- **Do not rely on raw commit hashes** (such as checking out a specific SHA inside automated scripts).
- If you encounter errors during `git pull` or `git checkout` after a history cleanup, perform a **fresh clone** or force-sync your local copy (`git fetch` followed by `git reset --hard origin/<branch>`).

---

## Credits
### Kilo Editor
- Feature: `--editor <namefile>`
- Source Code: `module/editor/kilo`
- Creator: [`antirez/kilo`](https://github.com/antirez/kilo)
- Readme: [`README.md`](module/iofs/editor/kilo-v0.0.1/README.md)
- License: [`LICENSE (BSD-2-Clause)`](module/iofs/editor/kilo-v0.0.1/LICENSE)
- Modified Info: [`modified_info.md`](module/iofs/editor/kilo-v0.0.1/modified_info.md)