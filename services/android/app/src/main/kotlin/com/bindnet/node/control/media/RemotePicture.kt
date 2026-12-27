package com.bindnet.node.control.media

import android.media.MediaCodec
import android.media.MediaCodecInfo
import android.media.MediaFormat
import android.os.Build
import android.os.Handler
import android.os.HandlerThread
import android.os.Process
import android.view.Surface
import com.bindnet.node.core.control.MediaPacket

/**
 * Descodifica o ecrã do computador (H.264) para uma Surface. Se este celular não
 * acompanha, larga imagens até à próxima imagem-chave em vez de acumular atraso.
 * Tudo corre na sua thread; as chamadas só lhe deixam trabalho.
 */
class RemotePicture(
    /** Falta uma imagem-chave há demasiado tempo. */
    askKeyFrame: () -> Unit,
    private val onFailure: (String) -> Unit,
) : AutoCloseable {
    private val thread = HandlerThread("bindnet-video", Process.THREAD_PRIORITY_DISPLAY).apply { start() }
    private val handler = Handler(thread.looper)
    private var surface: Surface? = null
    private var width = 0
    private var height = 0
    private var codec: MediaCodec? = null
    private val inputs = ArrayDeque<Int>()
    private val pending = ArrayDeque<MediaPacket>()
    private var waitingKey = true
    private var lastMicros = 0L
    private var failures = 0
    private val keyRequests = KeyRequests(askKeyFrame)

    /** Surface nova, ou null quando a anterior acabou; released diz quando já não é usada. */
    fun show(target: Surface?, released: () -> Unit = {}) = post {
        reset()
        surface = target
        released()
    }

    fun resize(width: Int, height: Int) = post {
        if (this.width == width && this.height == height) return@post
        reset()
        this.width = width
        this.height = height
    }

    fun play(packet: MediaPacket) = post {
        if (surface == null || width <= 0 || height <= 0) return@post
        // Ao mudar de canal pode chegar uma imagem já ultrapassada.
        if (!packet.key && (waitingKey || packet.micros <= lastMicros)) return@post keyRequests.askIfLate(waitingKey)
        if (packet.key) {
            waitingKey = false
            keyRequests.arrived()
        }
        lastMicros = packet.micros
        if (codec == null && !open(packet)) return@post
        pending += packet
        if (pending.size > MAX_PENDING) starve() else feed()
    }

    override fun close() {
        post {
            reset()
            surface = null
            thread.quitSafely()
        }
    }

    private fun post(work: () -> Unit) {
        handler.post(work)
    }

    private fun starve() {
        pending.clear()
        waitingKey = true
    }

    private fun open(first: MediaPacket): Boolean {
        val format = videoFormat(first, width, height)
        var fresh: MediaCodec? = null
        return try {
            fresh = MediaCodec.createDecoderByType(VIDEO_MIME)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R &&
                fresh.codecInfo.getCapabilitiesForType(VIDEO_MIME).isFeatureSupported(MediaCodecInfo.CodecCapabilities.FEATURE_LowLatency)
            ) format.setInteger(MediaFormat.KEY_LOW_LATENCY, 1)
            fresh.setCallback(DecoderEvents({ codec }, { inputs += it; feed() }, { failures = 0 }, ::failed), handler)
            fresh.configure(format, surface, null, 0)
            codec = fresh
            fresh.start()
            true
        } catch (error: Exception) {
            codec = null
            fresh?.release()
            failed(error)
            false
        }
    }

    private fun feed() {
        val target = codec ?: return
        while (inputs.isNotEmpty() && pending.isNotEmpty()) {
            val packet = pending.removeFirst()
            try {
                val buffer = target.getInputBuffer(inputs.first()) ?: return
                if (buffer.capacity() < packet.size) return starve()
                buffer.clear()
                buffer.put(packet.data, packet.offset, packet.size)
                target.queueInputBuffer(inputs.removeFirst(), 0, packet.size, packet.micros, if (packet.key) MediaCodec.BUFFER_FLAG_KEY_FRAME else 0)
            } catch (error: IllegalStateException) {
                return failed(error)
            }
        }
    }

    private fun failed(error: Exception) {
        reset()
        if (++failures >= MAX_FAILURES) onFailure("Este celular não conseguiu mostrar o ecrã (${error.message ?: "descodificador"}).")
    }

    private fun reset() {
        codec?.let { old ->
            codec = null
            runCatching { old.stop() }
            old.release()
        }
        inputs.clear()
        starve()
    }

    private companion object {
        const val MAX_PENDING = 12
        const val MAX_FAILURES = 3
    }
}
