package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.peer.closeQuietly
import com.bindnet.node.core.tunnel.OutsideNetwork
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.util.Timer
import kotlin.concurrent.schedule
import kotlinx.serialization.encodeToString

/**
 * Abre um canal ao computador: ligação, aperto de mão e apresentação. Partilha o
 * monitor da sessão, para o fecho dela apanhar o que ainda está a ligar.
 */
internal class LinkDialer(
    private val secret: ControlSecret,
    /** null: não se sabe quem emitiu o emparelhamento; experimentam-se os dois papéis. */
    issuer: Boolean?,
    private val greeting: Greeting,
    private val outside: OutsideNetwork,
    private val port: Int,
    /** Fluxo Bluetooth até ao endereço dado, ainda por ligar; null sem Bluetooth. */
    private val bluetooth: ((String) -> Wire)?,
    private val lock: Any,
    private val closed: () -> Boolean,
    private val greet: (Frame) -> Unit,
) {
    private val dialing = mutableSetOf<Wire>()
    @Volatile private var role = issuer

    /** As ligações ainda a meio. */
    fun pending(): List<Wire> = synchronized(lock) { dialing.toList() }

    fun open(medium: Medium, host: String): ControlLink {
        // Com o papel por saber, o computador recusa o errado sem responder.
        val roles = role?.let(::listOf) ?: listOf(true, false)
        var refusal: IOException? = null
        for (issuer in roles) {
            try {
                return dial(medium, host, issuer).also { role = issuer }
            } catch (error: HandshakeRefused) {
                refusal = error
            }
        }
        throw checkNotNull(refusal)
    }

    private fun dial(medium: Medium, host: String, issuer: Boolean): ControlLink {
        val wire = wireTo(medium, host)
        // O Bluetooth não tem prazo de leitura: sem isto, um computador calado prendia a
        // tentativa para sempre e o canal nunca mais era experimentado.
        val patience = if (medium != Medium.BLUETOOTH) null else {
            Timer("bindnet-control-patience", true).apply { schedule(HANDSHAKE_MS) { closeQuietly(wire) } }
        }
        try {
            synchronized(lock) {
                if (closed()) throw IOException("sessão fechada")
                dialing += wire
            }
            wire.connect()
            val channel = SecureChannel.dial(wire, medium.code, issuer, secret)
            channel.write(Frame(Frame.HELLO, ProtocolJson.encodeToString(greeting).toByteArray()))
            val hello = channel.read()
            if (hello.kind != Frame.HELLO) throw IOException("o computador não se apresentou")
            greet(hello)
            return ControlLink(channel, medium, host)
        } catch (error: Exception) {
            closeQuietly(wire)
            throw error
        } finally {
            patience?.cancel()
            synchronized(lock) { dialing -= wire }
        }
    }

    private fun wireTo(medium: Medium, host: String): Wire {
        if (medium == Medium.BLUETOOTH) return checkNotNull(bluetooth)(host)
        val address = if (medium == Medium.USB) InetAddress.getByName(ControlSession.LOOPBACK) else outside.resolve(host).first()
        val socket = if (medium == Medium.USB) Socket() else outside.tcpSocket(address)
        return SocketWire(socket, InetSocketAddress(address, port), CONNECT_TIMEOUT_MS)
    }

    private companion object {
        const val HANDSHAKE_MS = 15_000L
        const val CONNECT_TIMEOUT_MS = 2_500
    }
}
