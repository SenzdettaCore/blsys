# blsys
blsys adalah tool untuk memudahkan pembuatan script bash terutama yang berurusan dengan project building dan setup di linux. <br>
blsys dibuat agar script bash tidak bergantung pada binary external seperti:
- basename
- whoami
- chmod
- rm
- cat
- dan lain².

blsys ingin "seharusnya script pembuild harus mentah dan tidak butuh bnyak binary untuk berjalan". <br>
dengan blsys setidaknya kebergantungannya hanya pada blsys untuk urusan tugas dasar sampai menengah.

## Usage
blsys mempunya opsi opsi command line untuk urusan code generator, io, file system, dan yang lain². <br>
contohnya:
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

meskipun punya opsi command line dan bisa di install langsung dengan:
```bash
# NOTE: butuh sudo jika euid > 0

curl -sfL "https://raw.githubusercontent.com/SenzdettaCore/blsys/main/.artifact/prebuild/blsys-$(uname -o)-$(uname -m)" -o "${PREFIX:-/usr}/bin/blsys"
# atau via go jika os dan arch mu tidak didukung
GOPROXY='direct' GOBIN="${PREFIX:-/usr}/bin" go install -ldflags='-s -w' -trimpath 'https://github.com/SenzdettaCore/blsys@latest'

# NOTE: synax diatas tidak berlaku di shell selain bash, bungkus dengan:
bash -c "# kode tadi"
```

idealnya blsys digunakan sebagai build system dan itulah alasan aku membuatnya. <br>
cara memakainya di project mu, cukup jalankan:
```bash
cd to/my/project
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/install.sh' -o install.sh
curl -sfL 'https://raw.githubusercontent.com/SenzdettaCore/blsys/main/scripts/uninstall.sh' -o uninstall.sh
mkdir -p .blsys
touch .blsys/install.sh # ini tempatmu menulis cara membuild apps mu
touch .blsys/uninstall.sh # ini tempatmu menulis cara menghapus apps mu
```

atau dengan [gitflow](https://github.com/SenzdettaCore/gitflow). <br>
dan cara setupnya dengan:
```bash
cd to/my/project
mkdir -p .action
touch .action/checkout.gpc
# isi checkout.gpc dengan ini untuk mengambil install.sh dan uninstall.sh via gitflow
cat >> .action/checkout.gpc << 'EOF'
checkout: {
    'ruby/blsys' -> 'blsys.rb'
}
EOF
# NOTE: membutuhkan ruby terinstall.
```

lalu jalanlan:
```bash
# pastikan repo 'project' ada di dalam to/you/project, dan pastikan dia di muat oleh gitflow.
gitflow --runaction to/you/
```

tapi itu membutuhkan to/you/.gpconfig/ dan tambahkan to/you/gpignore.txt jika ingin meng-ignore suatu repo. <br>
jadi cara yang ini lebih cocok jika kamu juga menggunakan ekosistem gitflow.

## Pro VS Contra
### Manual (curl)
Pro: cara manual via curl cukup mudah dan tidak membutuhkan tool apesifik seperti gitflow. <br>
Contra: install.sh dan uninstall.sh tidak otomatis terupdate.

### GitFlow (ruby)
Pro: membutuhkan ruby dan gitflow terinstall. <br>
Contra: install.sh dan uninstall.sh akan otomatis di terupdate saat push atau via --runaction.

## Info
file .blsys/install.sh dan .blsys/uninstall.sh harus berupa fungsi. <br>
fungsi ini akan otomatis di panggil oleh install.sh dan uninstall.sh yang ada di root project (saat anda menjalankan curl tadi). <br>
dan user mu tidak perlu mengunduh blsys secara manual, script install.sh dan uninstall.sh di root, akan mengunduhnya secara otomatis, user cukup lakukan flow install seperti biasa:
```bash
git clone https://git/dev/repo
bash repo/install.sh # <options...>
# blsys akan otomatis terunduh ke system user
```

### Contoh .blsys/install.sh
```bash
function blsys::install() {
    # intruksi membuild aplikasi mu
}; readonly -f blsys::install
```

### Contoh .blsys/uninstall.sh
```bash
function blsys::uninstall() {
    # intruksi menghapus aplikasi mu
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

    ### intruksi spesifik untuk membuikd app mu disini...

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

    ### intruksi spesifik untuk menghapus app mu disini...

    trap - ERR EXIT
}; readonly -f blsys::uninstall
```

untuk contoh .blsys/install.sh dan .blsys/uninstall.sh kamu bisa liat repo² di [github.com/Senzdetta/](https://github.com/Senzdetta/).

## NOTE
idealnya bash versi user harus diatas 4.x, tapi blsys tidak menolaknya dan tetap menjaga compatibilitasnya, tapi bukan tidak mungkin jika ada sdikit banyak keanehan pada behaviour/flow tertentu. <br>
untuk macos/darwin, aku tidak terlalu menau soal itu, blsys hanya menargetkan linux dan android dan sudah pasti jalan disana, karna aku sendiri juga memakainya sebagai build system aplikasiku.

## --codegen
--codegen adalah awal dari semuanya. <br>
akan sangat panjang jika menulis dokumentasinya di sini. <br>
kamu bisa buka <code>https://raw.githubusercontent.com/SenzdettaCore/blsys/main/module/codegen/scripts/CATEGORY/NAME.md</code>. <br>
contohnya: [format/argsfmt](https://raw.githubusercontent.com/SenzdettaCore/blsys/main/module/codegen/scripts/format/argsfmt.md). <br>
jika itu terlalu sulit, bisa dengan buka langsung `module/codegen/script/` di repo ini dan telusuri .md nya.

## Demo
aku tau, membaca itu membosankan, silahkan lihat ini: <br>
[Demo Setup Manual](.artifact/video/manual.mp4) <br>
[Demo Setup Dengan Gitflow](.artifact/video/gitflow.mp4)