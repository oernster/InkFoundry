# One change to the tablet's own interface, run on the tablet by systemd so that a lost
# connection does not cut it short. InkFoundry puts the folders' names above this text,
# then runs it with the step and the run it belongs to; the outcome is left in a file.
#
# The method is remagic's (https://github.com/x-n2o/remagic, MIT, Copyright (c) 2026 Maxime):
# AppLoad stays out of xovi's reach until the table of the interface's resources has been
# made for this software; the first start is watched with restarts held back.
set -Eeuo pipefail

step=$1
run=$2
xovi=$HOME_DIR/xovi
appload=$xovi/extensions.d/appload.so
staged=$xovi/exthome/appload/.inkfoundry-appload.so
table=$xovi/exthome/qt-resource-rebuilder/hashtab
guard=$RUN_UNITS/xochitl.service.d/99-inkfoundry-watch.conf
mark=$WORK/$run.$step
lock=inkfoundry-step
held=300000000000 # nanoseconds; the hold ends by itself even if this script does not
scratch=
pid=

exec > "$mark.log" 2>&1

hold() { if [ -w "$POWER/wake_lock" ]; then echo "$lock $held" > "$POWER/wake_lock" || true; fi; }
release() { if [ -w "$POWER/wake_unlock" ]; then echo "$lock" > "$POWER/wake_unlock" || true; fi; }
interface_pid() { systemctl show xochitl --property=MainPID --value; }

# Out of the way: AppLoad's hooks must not run against a table that does not suit them.
stage() {
    if [ -f "$appload" ]; then
        mkdir -p "$(dirname "$staged")"
        mv "$appload" "$staged"
    fi
}

start_stock() {
    systemctl reset-failed xochitl || true
    if [ -x "$xovi/stock" ]; then "$xovi/stock"; fi
    systemctl reset-failed xochitl || true
    systemctl start xochitl
    systemctl is-active --quiet xochitl
}

install_xovi() {
    stage
    tar -xzf "$WORK/xovi.tar.gz" -C "$HOME_DIR"
    test -s "$xovi/xovi.so"
    test -x "$xovi/start"
    test -s "$xovi/extensions.d/qt-resource-rebuilder.so"
    # Several apps talk through the message broker, which arrives switched off.
    if [ -f "$xovi/inactive-extensions/xovi-message-broker.so" ]; then
        mv -f "$xovi/inactive-extensions/xovi-message-broker.so" "$xovi/extensions.d/"
    fi
    rm -f "$WORK/xovi.tar.gz"
}

install_appload() {
    scratch=$(mktemp -d "$WORK/appload.XXXXXX")
    tar -xzf "$WORK/AppLoad.tar.gz" -C "$scratch"
    test -s "$scratch/appload.so"
    mkdir -p "$(dirname "$staged")"
    cp "$scratch/appload.so" "$staged"
    rm -f "$appload"
    if [ -d "$scratch/shims" ]; then cp -R "$scratch/shims" "$xovi/exthome/appload/"; fi
    if [ -d "$scratch/exthome" ]; then cp -R "$scratch/exthome/." "$xovi/exthome/"; fi
    rm -f "$WORK/AppLoad.tar.gz"
}

# The interface is run once with only the resource rebuilder in it, which writes the table.
make_table() {
    test -s "$xovi/extensions.d/qt-resource-rebuilder.so"
    systemctl stop xochitl
    scratch=$(mktemp -d "$WORK/table.XXXXXX")
    mkdir -p "$scratch/extensions.d" "$(dirname "$table")"
    ln -s "$xovi/extensions.d/qt-resource-rebuilder.so" "$scratch/extensions.d/"
    rm -f "$table.new"
    XOVI_ROOT=$scratch QMLDIFF_HASHTAB_CREATE=$table.new QML_DISABLE_DISK_CACHE=1 \
        LD_PRELOAD=$TABLE_PRELOAD "$XOCHITL" > "$mark.xochitl" 2>&1 &
    pid=$!
    for _ in $(seq "$TABLE_LOOKS"); do
        if [ -s "$table.new" ] && grep -qF "Hashtab saved to $table.new" "$mark.xochitl"; then
            mv "$table.new" "$table"
            return 0
        fi
        if ! kill -0 "$pid" 2>/dev/null; then
            echo 'the interface ended before the table was written'
            return 1
        fi
        sleep "$TICK"
    done
    echo 'the table was not written in time'
    return 1
}

# A crash must not make the tablet restart again and again, so while the first start is
# watched systemd neither starts the interface again nor acts on its failure.
start_appload() {
    test -s "$table"
    if [ -s "$staged" ]; then mv "$staged" "$appload"; fi
    test -s "$appload"
    mkdir -p "$(dirname "$guard")"
    printf '[Unit]\nOnFailure=\nStartLimitAction=none\n[Service]\nRestart=no\n' > "$guard"
    systemctl daemon-reload
    since=$(date +%s)
    systemctl reset-failed xochitl || true
    "$xovi/start"
    first=$(interface_pid)
    test "$first" -gt 0
    for _ in $(seq "$WATCH_LOOKS"); do
        systemctl is-active --quiet xochitl
        test "$(interface_pid)" = "$first"
        sleep "$TICK"
    done
    grep -qF /xovi.so "$PROC/$first/maps"
    grep -qF /appload.so "$PROC/$first/maps"
    journalctl --no-pager -u xochitl --since="@$since" > "$mark.journal"
    if grep -qE 'panicked|Couldn.t resolve the hashed identifier' "$mark.journal"; then
        echo 'AppLoad does not suit the interface'
        return 1
    fi
    grep -qF 'Loaded external AppLoad hooks in main UI' "$mark.journal"
}

install_autostart() {
    mkdir -p "$HOME_DIR/xovi-autostart"
    cp "$WORK/autostart/"* "$HOME_DIR/xovi-autostart/"
    bash "$HOME_DIR/xovi-autostart/install.sh"
}

# The system partition is not opened when there is nothing to take out of it.
remove_autostart() {
    if [ -e "$ETC/systemd/system/xovi-autostart.service" ] || [ -d "$HOME_DIR/xovi-autostart" ]; then
        bash "$WORK/autostart/install.sh" remove
    fi
}

remove_xovi() {
    if grep -qF /xovi.so "$PROC/$(interface_pid)/maps"; then
        echo 'xovi is still in use'
        return 1
    fi
    rm -rf "${HOME_DIR:?}/xovi" "$HOME_DIR/.inkfoundry"
}

# What each step must put right however it ended.
undo_table() {
    if [ -n "$pid" ]; then
        kill "$pid" 2>/dev/null
        for _ in 1 2 3 4 5; do
            kill -0 "$pid" 2>/dev/null || break
            sleep "$TICK"
        done
        kill -9 "$pid" 2>/dev/null
        wait "$pid" 2>/dev/null
    fi
    rm -f "$table.new"
    systemctl reset-failed xochitl
    systemctl start xochitl
}

undo_start() {
    rm -f "$guard"
    systemctl daemon-reload
    if [ "$1" != 0 ]; then
        # Three presses of the power button must not try the same hooks again.
        stage
        start_stock
    fi
}

finish() {
    code=$?
    trap - EXIT INT TERM ERR
    set +e
    case $step in
    table) undo_table || code=1 ;;
    start) undo_start "$code" || code=1 ;;
    esac
    [ -z "$scratch" ] || rm -rf "$scratch"
    release
    if [ "$code" = 0 ]; then echo done > "$mark.new"; else echo failed > "$mark.new"; fi
    mv "$mark.new" "$mark.result"
}
trap finish EXIT
trap 'exit 1' INT TERM
trap 'echo "stopped at: $BASH_COMMAND"' ERR

hold
case $step in
stock) start_stock ;;
xovi) install_xovi ;;
appload) install_appload ;;
table) make_table ;;
start) start_appload ;;
autostart) install_autostart ;;
remove-autostart) remove_autostart ;;
remove-xovi) remove_xovi ;;
*) echo "no such step: $step"; exit 1 ;;
esac
