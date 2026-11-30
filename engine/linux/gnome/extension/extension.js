import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import St from 'gi://St';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';

const NAME = 'dev.acane.Tomoru.Shell';
const PATH = '/dev/acane/Tomoru/Shell';
const IFACE = 'dev.acane.Tomoru.Shell';
const XML = `<node><interface name="${IFACE}">
<method name="Watch"><arg type="u" name="app" direction="in"/></method>
<method name="Unwatch"/>
<signal name="Found"><arg type="s" name="text"/><arg type="i" name="x"/><arg type="i" name="y"/></signal>
<signal name="Dismissed"><arg type="i" name="x"/><arg type="i" name="y"/></signal>
</interface></node>`;
const SETTLE_MS = 300;
const POLL_MS = 50;
const BUTTONS = Clutter.ModifierType.BUTTON1_MASK | Clutter.ModifierType.BUTTON2_MASK | Clutter.ModifierType.BUTTON3_MASK;

class Watcher {
    constructor(service, sender, app) {
        this._service = service;
        this._sender = sender;
        this._app = app;
        this._gen = 0;
        this._settle = 0;
        this._poll = 0;
        this._shown = false;
        this._down = 0;
        this._vanish = Gio.bus_watch_name_on_connection(Gio.DBus.session, sender, Gio.BusNameWatcherFlags.NONE,
            null, () => service.unwatch(sender));
        this._selection = global.display.get_selection();
        this._owner = this._selection.connect('owner-changed', (_s, type, source) => this._changed(type, source));
        this._focus = global.display.connect('notify::focus-window', () => this._focused());
    }

    get sender() {
        return this._sender;
    }

    stop() {
        this._selection.disconnect(this._owner);
        global.display.disconnect(this._focus);
        Gio.bus_unwatch_name(this._vanish);
        this._clear();
        this._gen++;
    }

    _clear() {
        if (this._settle)
            GLib.source_remove(this._settle);
        if (this._poll)
            GLib.source_remove(this._poll);
        this._settle = this._poll = 0;
    }

    _emit(name, type, args) {
        Gio.DBus.session.emit_signal(this._sender, PATH, IFACE, name, new GLib.Variant(type, args));
    }

    _dismiss() {
        const [x, y] = global.get_pointer();
        this._shown = false;
        if (this._poll)
            GLib.source_remove(this._poll);
        this._poll = 0;
        this._emit('Dismissed', '(ii)', [x, y]);
    }

    _changed(type, source) {
        if (type !== Meta.SelectionType.SELECTION_PRIMARY)
            return;
        const gen = ++this._gen;
        this._clear();
        if (this._shown)
            this._dismiss();
        if (!source || !source.get_mimetypes().some(m => m.startsWith('text/plain') || m === 'UTF8_STRING'))
            return;
        this._settle = GLib.timeout_add(GLib.PRIORITY_DEFAULT, SETTLE_MS, () => this._settled(gen));
    }

    _settled(gen) {
        const [x, y, mods] = global.get_pointer();
        if (mods & Clutter.ModifierType.BUTTON1_MASK) {
            this._settle = GLib.timeout_add(GLib.PRIORITY_DEFAULT, POLL_MS, () => this._settled(gen));
            return GLib.SOURCE_REMOVE;
        }
        this._settle = 0;
        St.Clipboard.get_default().get_text(St.ClipboardType.PRIMARY, (_c, text) => {
            if (gen !== this._gen || !text)
                return;
            this._emit('Found', '(sii)', [text, x, y]);
            this._shown = true;
            this._down = mods & BUTTONS;
            this._poll = GLib.timeout_add(GLib.PRIORITY_DEFAULT, POLL_MS, () => this._polled());
        });
        return GLib.SOURCE_REMOVE;
    }

    _polled() {
        const down = global.get_pointer()[2] & BUTTONS;
        if (down & ~this._down) {
            this._poll = 0;
            this._dismiss();
            return GLib.SOURCE_REMOVE;
        }
        this._down = down;
        return GLib.SOURCE_CONTINUE;
    }

    _focused() {
        const w = global.display.focus_window;
        if (w && w.get_pid() === this._app)
            return;
        this._gen++;
        this._clear();
        if (this._shown)
            this._dismiss();
    }
}

class Service {
    constructor() {
        this._watcher = null;
        this._object = Gio.DBusExportedObject.wrapJSObject(XML, this);
        this._object.export(Gio.DBus.session, PATH);
        this._name = Gio.bus_own_name_on_connection(Gio.DBus.session, NAME, Gio.BusNameOwnerFlags.NONE, null, null);
    }

    stop() {
        this.unwatch();
        Gio.bus_unown_name(this._name);
        this._object.unexport();
    }

    unwatch(sender) {
        if (!this._watcher || (sender && this._watcher.sender !== sender))
            return;
        this._watcher.stop();
        this._watcher = null;
    }

    WatchAsync([app], invocation) {
        this.unwatch();
        this._watcher = new Watcher(this, invocation.get_sender(), app);
        invocation.return_value(null);
    }

    UnwatchAsync(_params, invocation) {
        this.unwatch(invocation.get_sender());
        invocation.return_value(null);
    }
}

export default class TomoruSelection extends Extension {
    enable() {
        this._service = new Service();
    }

    disable() {
        this._service.stop();
        this._service = null;
    }
}
