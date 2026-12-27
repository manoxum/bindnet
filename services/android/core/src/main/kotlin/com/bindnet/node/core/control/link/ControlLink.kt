package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.peer.closeQuietly
import java.io.IOException
import java.nio.ByteBuffer
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

/** Por onde passa um canal, como se anuncia no pedido. */
enum class Medium(val code: Int) { NETWORK(1), BLUETOOTH(2), USB(3) }

/** Um canal que LinkSet pode escolher. */
internal interface Path {
    val alive: Boolean

    /** Tempo de ida e volta suavizado, em ms; null até à primeira medição. */
    val millis: Double?

    fun send(frame: Frame)
}

/** Canal vivo até ao computador, já apresentado (HELLO nos dois sentidos). */
internal class ControlLink(private val channel: SecureChannel, val medium: Medium, val host: String) : Path {
    private val queue = SendQueue()
    private val done = CountDownLatch(1)
    @Volatile override var millis: Double? = null
        private set
    @Volatile private var heard = System.nanoTime()

    override val alive: Boolean get() = done.count > 0

    override fun send(frame: Frame) = queue.push(frame)

    /** Lê até o canal cair; receive é chamado por ordem, nesta thread. */
    fun run(receive: (Frame) -> Unit) {
        // Pouco no núcleo: o que não saiu espera na nossa fila, onde os movimentos se juntam.
        (channel.wire as? SocketWire)?.socket?.let { socket ->
            runCatching { socket.sendBufferSize = SEND_BUFFER }
            runCatching { socket.trafficClass = EXPEDITED }
        }
        channel.wire.timeoutMs = DEAD_AFTER_MS
        heard = System.nanoTime()
        // Gestos e imagem à frente do resto do app: acordar tarde é atraso que se vê.
        Thread.currentThread().priority = Thread.MAX_PRIORITY
        thread(name = "bindnet-control-send", isDaemon = true, priority = Thread.MAX_PRIORITY) { write() }
        thread(name = "bindnet-control-ping", isDaemon = true) { ping() }
        try {
            while (alive) {
                val frame = channel.read()
                heard = System.nanoTime()
                when (frame.kind) {
                    Frame.PING -> send(Frame(Frame.PONG, frame.data))
                    Frame.PONG -> measure(frame.data)
                    else -> receive(frame)
                }
            }
        } catch (_: IOException) {
            // O canal caiu ou foi fechado: quem o abriu volta a tentar.
        } finally {
            close()
        }
    }

    private fun write() {
        try {
            while (true) channel.write(queue.take() ?: break)
        } catch (_: IOException) {
            // O leitor dá conta do mesmo.
        } finally {
            close()
        }
    }

    private fun ping() {
        do {
            // Há meios sem prazo de leitura: um canal calado é fechado daqui.
            if (System.nanoTime() - heard > DEAD_AFTER_MS * 1_000_000L) return close()
            send(Frame(Frame.PING, ByteBuffer.allocate(8).putLong(System.nanoTime()).array()))
        } while (!done.await(PING_EVERY_MS, TimeUnit.MILLISECONDS))
    }

    private fun measure(data: ByteArray) {
        if (data.size != 8) return
        val sample = (System.nanoTime() - ByteBuffer.wrap(data).getLong()) / 1e6
        if (sample <= 0 || sample > 60_000) return
        millis = millis?.let { it + (sample - it) / 4 } ?: sample
    }

    /** Fecha depois de sair o que está na fila, sem esperar por um canal parado. */
    fun finish() {
        queue.finish()
        thread(name = "bindnet-control-end", isDaemon = true) {
            done.await(FINISH_MS, TimeUnit.MILLISECONDS)
            close()
        }
    }

    fun close() {
        done.countDown()
        queue.close()
        closeQuietly(channel.wire)
    }

    private companion object {
        const val PING_EVERY_MS = 1_000L
        const val DEAD_AFTER_MS = 5_000
        const val FINISH_MS = 1_000L
        const val SEND_BUFFER = 8 * 1024

        /** Voz e interação primeiro nas filas do Wi-Fi (WMM), como no computador. */
        const val EXPEDITED = 0xB8
    }
}
