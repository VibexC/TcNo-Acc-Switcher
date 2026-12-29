"""Collect root license and notice texts from the exact modules in a Windows executable."""
from pathlib import Path
import re
import subprocess
import sys


def run(*args):
    return subprocess.check_output(['go', *args], text=True, encoding='utf8').strip()


def escaped(name):
    return re.sub('[A-Z]',lambda m:'!'+m.group().lower(),name)


def collect(executable):
    info=run('version','-m',executable).splitlines()
    runtime=info[0].split()[-1]
    if runtime != run('env','GOVERSION'):
        raise ValueError('Run with the same Go toolchain that built the executable')
    modules=[row.split()[1:3] for row in info if row.strip().startswith('dep\t')]
    if not modules or any(row.strip().startswith('=>') for row in info):
        raise ValueError('Missing module data or module replacement requires manual review')
    root=Path(run('env','GOMODCACHE'))
    rows=[('Go runtime '+runtime, Path(run('env','GOROOT')))]
    for name,version in modules:
        rows.append((name+' '+version,root/(escaped(name)+'@'+escaped(version))))
    sections={}
    missing=[]
    for label,folder in rows:
        files=[f for f in folder.iterdir() if f.is_file() and re.match(r'^(license|licence|notice|copying|patents)([._-]|$)',f.name,re.I)]
        if not files: missing.append(label)
        for file in sorted(files):
            text=file.read_text('utf-8-sig').strip()
            if text:sections.setdefault(text,[]).append(label+' / '+file.name)
    if missing:raise SystemExit('Missing root licenses for '+', '.join(missing))
    output=['Go standard library and '+str(len(modules))+' linked modules. Also retain OPEN_SOURCE_LICENSES.txt.']
    for text,labels in sections.items():output.append('\n'.join(labels)+'\n\n'+text)
    Path('GO-NOTICES.txt').write_text('\n\n'.join(output)+'\n','utf8')
    print(output[0])


if __name__=='__main__':
    collect(sys.argv[1])
