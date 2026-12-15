"""Embedded worker for the Cadence interpreter. Job parameters are JSON, not code."""
import ctypes
from ctypes import wintypes
import hashlib
import hmac
import json
import os
import struct
import sys
from contextlib import contextmanager


EVENT = r'Local\SparaPortcutCadence.Executing.v1'


kernel = ctypes.WinDLL('kernel32', use_last_error=True)
kernel.CreateFileW.argtypes = [wintypes.LPCWSTR, wintypes.DWORD, wintypes.DWORD,
                               wintypes.LPVOID, wintypes.DWORD, wintypes.DWORD, wintypes.HANDLE]
kernel.CreateFileW.restype = wintypes.HANDLE
kernel.GetFileInformationByHandle.argtypes = [wintypes.HANDLE, wintypes.LPVOID]
kernel.GetFileInformationByHandleEx.argtypes = [wintypes.HANDLE, ctypes.c_int, wintypes.LPVOID, wintypes.DWORD]
kernel.SetFileInformationByHandle.argtypes = kernel.GetFileInformationByHandleEx.argtypes
kernel.CloseHandle.argtypes = [wintypes.HANDLE]


class FileInfo(ctypes.Structure):
    _fields_ = [('attributes', wintypes.DWORD), ('times', wintypes.FILETIME * 3),
                ('volume', wintypes.DWORD), ('size_high', wintypes.DWORD),
                ('size_low', wintypes.DWORD), ('links', wintypes.DWORD),
                ('high', wintypes.DWORD), ('low', wintypes.DWORD)]


class BasicInfo(ctypes.Structure):
    _fields_ = [('created', ctypes.c_int64), ('accessed', ctypes.c_int64),
                ('modified', ctypes.c_int64), ('changed', ctypes.c_int64),
                ('attributes', wintypes.DWORD)]


@contextmanager
def file_handle(path, access=0x80, share=7):
    # OPEN_EXISTING | FILE_FLAG_OPEN_REPARSE_POINT; never follow a replaced leaf.
    h = kernel.CreateFileW(path, access, share, None, 3, 0x00200000, None)
    if h == wintypes.HANDLE(-1).value:
        error = ctypes.get_last_error()
        if error != 2:
            raise OSError('Cannot check ' + path + ': ' + str(ctypes.WinError(error)))
        yield None
        return
    try:
        yield h
    finally:
        kernel.CloseHandle(h)


def snapshot(h, path):
    if h is None:
        return None
    info, basic = FileInfo(), BasicInfo()
    if not (kernel.GetFileInformationByHandle(h, ctypes.byref(info)) and
            kernel.GetFileInformationByHandleEx(h, 0, ctypes.byref(basic), ctypes.sizeof(basic))):
        raise ctypes.WinError(ctypes.get_last_error())
    if info.attributes & 0x410 or info.links != 1 or not (info.high or info.low):
        raise ValueError('Expected a unique regular file: ' + path)
    return dict(Volume=info.volume, High=info.high, Low=info.low, Links=info.links,
                Size=(info.size_high << 32) | info.size_low,
                Modified=basic.modified, Changed=basic.changed)


def stamp(path):
    with file_handle(path) as h:
        return snapshot(h, path)


def check(path, expected):
    if stamp(path) != expected:
        raise RuntimeError('File changed since preflight: ' + path)


def remove_created(path, expected):
    # DELETE | FILE_READ_ATTRIBUTES, FileDispositionInfo on the verified handle.
    with file_handle(path, 0x10080, 1) as h:
        if h is None:
            return
        if snapshot(h, path) != expected:
            raise RuntimeError('Keeping changed sidecar: ' + path)
        delete = wintypes.BOOL(True)
        if not kernel.SetFileInformationByHandle(h, 4, ctypes.byref(delete), ctypes.sizeof(delete)):
            raise ctypes.WinError(ctypes.get_last_error())


def run(plan, send, namespace):
    import curvedb
    seq = 0

    def call(label, fn, *args):
        nonlocal seq
        seq += 1
        step = 'Step %d %s' % (seq, label)
        send(b'P', step + ' started')
        try:
            value = fn(*args)
        except Exception as exc:
            send(b'P', step + ' raised ' + repr(exc))
            raise
        send(b'P', step + ' returned ' + repr(value))
        return value

    def close_networks(opened):
        failing = sys.exc_info()[0] is not None
        errors = []
        for path, lookup in reversed(opened):
            try:
                if lookup and not call('curvedb.find_network', curvedb.find_network, path):
                    continue
                if call('curvedb.close_curve_files', curvedb.close_curve_files, [path]) is False:
                    raise RuntimeError('Close returned False')
            except Exception as exc:
                errors.append(path + ': ' + repr(exc))
                send(b'P', 'Close failed: ' + errors[-1])
        if errors and not failing:
            raise RuntimeError('Close failed: ' + '; '.join(errors))

    targets = plan['targets']
    for path, expected in targets.items():
        check(path, expected)
    for job in plan['jobs']:
        check(job['source'], job['stamp'])
    total = sum(len(job['outputs']) for job in plan['jobs'])
    done = 0
    for job in plan['jobs']:
        src = job['source']
        created = {}
        opened = []
        send(b'P', 'Loading ' + src)
        try:
            with file_handle(src, share=1) as source:
                if snapshot(source, src) != job['stamp']:
                    raise RuntimeError('Source changed before load: ' + src)
                opened.append((src, False))
                call('curvedb.load_curve_files', curvedb.load_curve_files, [src])
                check(src, job['stamp'])
            if job['outputs'][0].get('states'):
                view = call('curvedb.get_view_manager', curvedb.get_view_manager)
                call('view.update_view', view.update_view, dict(Source='S', Method='Amplitude', XLog=False, YLog=True))
            network = call('curvedb.find_network', curvedb.find_network, src)
            for out in job['outputs']:
                path = out['file']
                ckt = os.path.splitext(path)[0] + '.ckt'
                check(src, job['stamp'])
                check(ckt, None)
                if 'network' in out:
                    check(out['network'], targets[out['network']])
                opts = dict(Network=src, FileName=path, MatrixType='S', CurveFileType='TouchStone', MatrixDataType='RI', FreqUnit='HZ')
                if 'order' in out:
                    call('network.set_matrix_port_rearrangement', network.set_matrix_port_rearrangement, {'SingleMode': out['order']})
                else:
                    rows = [name + ' , ' + state for name, state in zip(job['names'], out['states'])]
                    call('network.set_matrix_reduction', network.set_matrix_reduction, rows)
                    opts.update(Network=out['network'], SaveInAFS=False, PassivityEnforce=False, MixedMode=False)
                check(path, targets[path])
                check(ckt, None)
                opened.append((path, 'order' in out))
                if call('curvedb.save_curve', curvedb.save_curve, opts) is False:
                    raise RuntimeError('Save failed: ' + path)
                created[path] = stamp(ckt)
        finally:
            close_networks(opened)
        for path, sidecar in created.items():
            after = stamp(path)
            if not after or not after['Size'] or after == targets[path]:
                raise RuntimeError('Output update not confirmed; keeping .ckt: ' + path)
            if sidecar is not None:
                ckt = os.path.splitext(path)[0] + '.ckt'
                call('remove_created', remove_created, ckt, sidecar)
            done += 1
            send(b'P', 'Completed %d/%d: %s' % (done, total, path))
    if plan['close']:
        sigrity = namespace.get('sigrity')
        if sigrity is None:
            import sigrity
        send(b'X')
        call('sigrity.exit', sigrity.exit, False)


def main(namespace, conn, key, nonce, receive):
    def mac(data):
        return hmac.new(key, data, hashlib.sha256).digest()

    length = receive(conn, 8)
    size, = struct.unpack('!Q', length)
    if size > 64 * 1024 * 1024 or not hmac.compare_digest(receive(conn, 32), mac(b'size' + nonce + length)):
        raise ValueError('Invalid job header')
    kernel.CreateEventW.argtypes = [wintypes.LPVOID, wintypes.BOOL, wintypes.BOOL, wintypes.LPCWSTR]
    kernel.CreateEventW.restype = wintypes.HANDLE
    handle = kernel.CreateEventW(None, True, False, EVENT)
    if not handle:
        raise ctypes.WinError(ctypes.get_last_error())
    try:
        conn.sendall(b'G')
        data = receive(conn, size)
        if not hmac.compare_digest(receive(conn, 32), mac(nonce + data)):
            raise ValueError('Invalid job signature')
        plan = json.loads(data.decode('ascii'))
        conn.sendall(b'R')
        conn.settimeout(None)
    except BaseException:
        kernel.CloseHandle(wintypes.HANDLE(handle))
        raise

    def send(kind, text=None):
        frame = kind
        if text is not None:
            data = text.encode('utf8', 'replace')[:32768]
            frame += struct.pack('!I', len(data)) + data
        try:
            conn.sendall(frame)
        except OSError:
            pass

    try:
        run(plan, send, namespace)
    except Exception as exc:
        # Native work may continue after an error. Process exit releases the guard.
        send(b'E', type(exc).__name__ + ': ' + str(exc))
        raise
    kernel.CloseHandle(wintypes.HANDLE(handle))
    send(b'D')
