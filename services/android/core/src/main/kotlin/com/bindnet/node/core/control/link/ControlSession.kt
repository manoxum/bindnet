package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.FileAnswer
import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.peer.closeQuietly
import com.bindnet.node.core.tunnel.OutsideNetwork
import java.io.IOException
import kotlin.concurrent.thread
import kotlinx.serialization.encodeToString

/**
 * Ligação de controle ao computador por todos os endereços ao mesmo tempo: os do
 * emparelhamento, os que ele anuncia e o cabo USB (`adb reverse` põe o computador em
 * 127.0.0.1). Cada endereço volta a ligar-se sozinho até close().
 */
class ControlSession(
    secret: ControlSecret,
    /** null: não se sabe quem emitiu o emparelhamento; experimentam-se os dois papéis. */
    issuer: Boolean?,
    hosts: List<String>,
    greeting: Greeting,
    outside: OutsideNetwork,
    private val listener: ControlListener,
    port: Int = PORT,
    /** Fluxo Bluetooth até ao endereço dado, ainda por ligar; null sem Bluetooth. */
    private val bluetooth: ((String) -> Wire)? = null,
) : AutoCloseable {
    private val links = LinkSet<ControlLink>()
    private val known = mutableSetOf<String>()
    private val lock = Object()
    @Volatile private var closed = false
    private var round = 0
    private val dialer = LinkDialer(secret, issuer, greeting, outside, port, bluetooth, lock, { closed }, ::greet)

    init {
        follow(Medium.USB, LOOPBACK)
        hosts.forEach { follow(Medium.NETWORK, it) }
        thread(name = "bindnet-control-links", isDaemon = true) { watch() }
    }

    /** false se não há canal: não vale a pena guardar movimentos para depois. */
    fun send(frame: Frame): Boolean = !closed && links.send(frame)

    /** A rede mudou: tenta já todos os endereços. */
    fun retryNow() = synchronized(lock) {
        round++
        lock.notifyAll()
    }

    /** Larga o que estiver premido e fecha. */
    override fun close() {
        synchronized(lock) {
            if (closed) return
            links.send(Frame(Frame.LEAVE))
            closed = true
            lock.notifyAll()
        }
        links.all().forEach { it.finish() }
        // Fechar um socket a meio de ligar interrompe-o; nunca na thread de quem chama.
        thread(name = "bindnet-control-end", isDaemon = true) { dialer.pending().forEach(::closeQuietly) }
    }

    private fun follow(medium: Medium, host: String) {
        synchronized(lock) { if (closed || known.size >= MAX_HOSTS || !known.add(host)) return }
        thread(name = "bindnet-control-$host", isDaemon = true) {
            var failures = 0
            while (!closed) {
                val seen = synchronized(lock) { round }
                val link = runCatching { dialer.open(medium, host) }.getOrNull()
                failures = if (link == null) failures + 1 else 0
                link?.let(::serve)
                pause(seen, if (medium == Medium.USB || failures < QUICK_TRIES) QUICK_RETRY_MS else SLOW_RETRY_MS)
            }
        }
    }

    private fun pause(seen: Int, millis: Long) = synchronized(lock) {
        if (!closed && round == seen) lock.wait(millis)
    }

    private fun serve(link: ControlLink) {
        links.add(link)
        // Fechou-se entretanto: este canal já não entrou no fim dos outros.
        if (closed) link.close()
        report()
        link.run(::receive)
        links.remove(link)
        report()
    }

    private fun receive(frame: Frame) {
        when (frame.kind) {
            Frame.HELLO -> greet(frame)
            Frame.OFFER -> refuseFile(frame)
            else -> if (!closed) listener.onFrame(frame)
        }
    }

    /** Os ficheiros têm o seu próprio caminho neste app; sem resposta o computador ficava à espera. */
    private fun refuseFile(frame: Frame) {
        val offer = runCatching { ProtocolJson.decodeFromString<FileAnswer>(String(frame.data)) }.getOrNull() ?: return
        val answer = FileAnswer(offer.id, "este celular recebe ficheiros em «Ficheiros», no app")
        send(Frame(Frame.ANSWER, ProtocolJson.encodeToString(answer).toByteArray()))
    }

    private fun greet(frame: Frame) {
        val peer = runCatching { ProtocolJson.decodeFromString<Greeting>(String(frame.data)) }.getOrNull()
            ?: throw IOException("apresentação inválida")
        listener.onGreeting(peer)
        peer.addresses.orEmpty().mapNotNull(::announcedHost).forEach { follow(Medium.NETWORK, it) }
        if (bluetooth != null && deviceAddress.matches(peer.bluetooth)) follow(Medium.BLUETOOTH, peer.bluetooth.uppercase())
    }

    /** As latências mudam sem mais nada acontecer. */
    private fun watch() {
        while (!closed) {
            report()
            Thread.sleep(REPORT_EVERY_MS)
        }
    }

    private fun report() {
        if (closed) return
        val active = links.choose()
        listener.onLinks(links.all().map { LinkInfo(it.medium, it.host, it.millis, it === active) }.sortedByDescending { it.active })
    }

    companion object {
        const val PORT = 8533
        internal const val LOOPBACK = "127.0.0.1"
        private const val MAX_HOSTS = 18
        private val deviceAddress = Regex("^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$")
        private const val QUICK_TRIES = 4
        private const val QUICK_RETRY_MS = 3_000L
        private const val SLOW_RETRY_MS = 10_000L
        private const val REPORT_EVERY_MS = 1_000L
    }
}
