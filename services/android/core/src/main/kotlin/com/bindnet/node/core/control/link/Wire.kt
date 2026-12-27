package com.bindnet.node.core.control.link

import java.io.InputStream
import java.io.OutputStream
import java.net.InetSocketAddress
import java.net.Socket

/** Fluxo até ao computador: um socket de rede ou o que o aparelho tiver (Bluetooth). */
interface Wire : AutoCloseable {
    /** Bloqueia; close() noutra thread interrompe. */
    fun connect()
    val input: InputStream
    val output: OutputStream

    /** Silêncio máximo numa leitura; sem efeito onde o meio não o permite. */
    var timeoutMs: Int
}

/** target null: o socket já vem ligado. */
class SocketWire(val socket: Socket, private val target: InetSocketAddress? = null, private val connectMs: Int = 0) : Wire {
    override fun connect() {
        target?.let { socket.connect(it, connectMs) }
        socket.tcpNoDelay = true
    }

    override val input: InputStream get() = socket.getInputStream()
    override val output: OutputStream get() = socket.getOutputStream()
    override var timeoutMs: Int
        get() = socket.soTimeout
        set(value) { socket.soTimeout = value }

    override fun close() = socket.close()
}
