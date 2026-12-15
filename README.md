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

# optional:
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
```

Next, put your app's install/build logic in `.blsys/install.sh`:
```bash
function blsys::install() {
    # available symbols:
        # import (function)
        # $__root__ (variable)
        # $manifest (variable)

    # Your install logic goes here
}; readonly -f blsys::install
```

And put your app's removal logic in `.blsys/uninstall.sh`:
```bash
function blsys::uninstall() {
    # available symbols:
        # import (function)
        # $__root__ (variable)
        # $manifest (variable)

    # Your uninstall logic goes here
}; readonly -f blsys::uninstall
```

Both functions get *sourced* and called automatically by BLSYS. <br>
As a *developer*, you only need to worry about the files inside `.blsys/*`. <br>
No need to touch `install.sh` or `uninstall.sh` in the *root*, since all they do is *bootstrap* BLSYS onto the user's machine and then run your logic.

> **Example implementation:** Check out the repos at [Senzdetta](https://github.com/Senzdetta/) for projects that use BLSYS.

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

Or if you're unsure about using `config::getmanifest` (a built-in module), you can use `blsys --manifest manifest.meta --get [<group>].<key>`.

---

### 2. As a User (Installing an App That Uses BLSYS)
If you just want to install an app that already uses BLSYS, no complicated setup needed, just run:
```bash
git clone https://github.com/dev/repo.git
bash repo/install.sh # <extra options if available...>
```

BLSYS will install itself automatically if it's not there yet, and the app setup will run on its own. <br>
Basically: **just use it / ready to go**.

## Extra Info
* **Bash version:** BLSYS doesn't flat-out reject Bash versions `<= 4.4`, but it's strongly recommended to use something newer than that.

---

## Credits
### Kilo Editor
- Feature: `--editor <namefile>`
- Source Code: `module/editor/kilo`
- Creator: [`antirez/kilo`](https://github.com/antirez/kilo)
- Readme: [`README.md`](module/editor/kilo/README.md)
- License: [`LICENSE (BSD-2-Clause)`](module/editor/kilo/LICENSE)
- Modified Info: [`modified_info.md`](module/editor/kilo/modified_info.md)