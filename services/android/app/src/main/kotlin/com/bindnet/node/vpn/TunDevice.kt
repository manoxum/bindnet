package com.bindnet.node.vpn

import android.os.ParcelFileDescriptor
import android.system.ErrnoException
import android.system.Os
import android.system.OsConstants
import android.system.StructPollfd
import com.bindnet.node.core.tunnel.PacketDevice
import java.io.FileDescriptor

/**
 * Descritor do túnel. A leitura espera em poll junto com um pipe: fechar o
 * descritor não acorda uma leitura bloqueada, escrever no pipe acorda.
 */
class TunDevice(private val tunnel: ParcelFileDescriptor) : PacketDevice, AutoCloseable {
    private val pipe = Os.pipe()
    private val polled = arrayOf(watch(tunnel.fileDescriptor), watch(pipe[0]))
    @Volatile private var closed = false

    override fun read(buffer: ByteArray): Int {
        while (!closed) {
            try {
                Os.poll(polled, -1)
                if (closed || polled[1].revents.toInt() != 0) return -1
                return Os.read(tunnel.fileDescriptor, buffer, 0, buffer.size).takeIf { it > 0 } ?: -1
            } catch (error: ErrnoException) {
                if (error.errno != OsConstants.EAGAIN && error.errno != OsConstants.EINTR) return -1
            }
        }
        return -1
    }

    override fun write(packet: ByteArray, length: Int) {
        // Um pacote perdido (fila cheia) é retransmitido pelo TCP do kernel.
        if (!closed) runCatching { Os.write(tunnel.fileDescriptor, packet, 0, length) }
    }

    /** Acorda a leitura; os descritores fecham-se em release, depois de ela sair. */
    override fun close() {
        closed = true
        runCatching { Os.write(pipe[1], byteArrayOf(1), 0, 1) }
    }

    fun release() {
        runCatching { tunnel.close() }
        pipe.forEach { runCatching { Os.close(it) } }
    }

    private fun watch(descriptor: FileDescriptor) = StructPollfd().apply {
        fd = descriptor
        events = OsConstants.POLLIN.toShort()
    }
}
