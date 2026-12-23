// Ajoute l'icône, la version et le manifeste à l'exécutable.
import * as R from 'resedit';
import fs from 'fs';
const [src, dst, version] = process.argv.slice(2);
const raw = fs.readFileSync(src);
const pe = raw.readUInt32LE(0x3c);
raw.writeUInt32LE(0, pe + 12); raw.writeUInt32LE(0, pe + 16);
const exe = R.NtExecutable.from(raw), res = R.NtExecutableResource.from(exe);
const ico = R.Data.IconFile.from(fs.readFileSync(new URL('icone.ico', import.meta.url)));
R.Resource.IconGroupEntry.replaceIconsForResource(res.entries, 1, 1033, ico.icons.map(i => i.data));
const [a, b, c] = version.split('.').map(Number), v = R.Resource.VersionInfo.createEmpty();
v.lang = 1033; v.setFileVersion(a, b, c, 0, 1033); v.setProductVersion(a, b, c, 0, 1033);
v.setStringValues({ lang: 1033, codepage: 1200 }, { FileDescription: 'NMS Mod Config Menu', ProductName: 'NMS Mod Config Menu', OriginalFilename: 'NMS-Mod-Config-Menu.exe' });
v.outputToResourceEntries(res.entries);
const m = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo><application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness></windowsSettings></application></assembly>';
res.entries.push({ type: 24, id: 1, lang: 1033, codepage: 1200, bin: new TextEncoder().encode(m).buffer });
res.outputResource(exe);
fs.writeFileSync(dst, Buffer.from(exe.generate()));
