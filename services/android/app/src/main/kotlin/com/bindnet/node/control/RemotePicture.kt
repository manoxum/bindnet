package com.bindnet.node.control

import android.media.MediaCodec
import android.media.MediaCodecInfo
import android.media.MediaFormat
import android.os.Build
import android.os.Handler
import android.os.HandlerThread
import android.os.Process
import android.os.SystemClock
import android.view.Surface
import com.bindnet.node.core.control.AnnexB
import com.bindnet.node.core.control.MediaPacket
import java.nio.ByteBuffer

/**
 * Descodifica o ecrã do computador (H.264) para uma Surface. Se este celular não
 * acompanha, larga imagens até à próxima imagem-chave em vez de acumular atraso.
 * Tudo corre na sua thread; as chamadas só lhe deixam trabalho.
 */
class RemotePicture(
    /** Falta uma imagem-chave há demasiado tempo. */
    private val askKeyFrame: () -> Unit,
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
    private var askAt = 0L
    private var askEvery = ASK_FIRST_MS
    private var failures = 0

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
        if (!packet.key && (waitingKey || packet.micros <= lastMicros)) return@post askIfLate()
        if (packet.key) {
            waitingKey = false
            askEvery = ASK_FIRST_MS
            askAt = 0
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

    private fun askIfLate() {
        if (!waitingKey) return
        val now = SystemClock.uptimeMillis()
        if (askAt == 0L) askAt = now + askEvery
        if (now < askAt) return
        askEvery = minOf(askEvery * 2, ASK_LAST_MS)
        askAt = now + askEvery
        askKeyFrame()
    }

    private fun starve() {
        pending.clear()
        waitingKey = true
    }

    private fun open(first: MediaPacket): Boolean {
        val format = MediaFormat.createVideoFormat(MIME, width, height)
        AnnexB.parameterSets(first)?.let { (sps, pps) ->
            format.setByteBuffer("csd-0", ByteBuffer.wrap(sps))
            format.setByteBuffer("csd-1", ByteBuffer.wrap(pps))
        }
        format.setInteger(MediaFormat.KEY_MAX_INPUT_SIZE, (width * height * 3 / 2).coerceIn(MIN_INPUT, MAX_INPUT))
        format.setInteger(MediaFormat.KEY_PRIORITY, 0)
        // Descodificar o mais depressa possível, sem guardar imagens para reordenar. As chaves
        // «vendor» são dos chips Qualcomm; os outros ignoram-nas.
        format.setInteger(MediaFormat.KEY_OPERATING_RATE, Short.MAX_VALUE.toInt())
        format.setInteger("vendor.qti-ext-dec-low-latency.enable", 1)
        format.setInteger("vendor.qti-ext-dec-picture-order.enable", 1)
        var fresh: MediaCodec? = null
        return try {
            fresh = MediaCodec.createDecoderByType(MIME)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R &&
                fresh.codecInfo.getCapabilitiesForType(MIME).isFeatureSupported(MediaCodecInfo.CodecCapabilities.FEATURE_LowLatency)
            ) format.setInteger(MediaFormat.KEY_LOW_LATENCY, 1)
            fresh.setCallback(Events(), handler)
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

    /** Chegam na thread do descodificador; as de um já fechado ignoram-se. */
    private inner class Events : MediaCodec.Callback() {
        override fun onInputBufferAvailable(source: MediaCodec, index: Int) {
            if (source !== codec) return
            inputs += index
            feed()
        }

        override fun onOutputBufferAvailable(source: MediaCodec, index: Int, info: MediaCodec.BufferInfo) {
            if (source !== codec) return
            failures = 0
            runCatching { source.releaseOutputBuffer(index, true) }
        }

        override fun onOutputFormatChanged(source: MediaCodec, format: MediaFormat) = Unit

        override fun onError(source: MediaCodec, error: MediaCodec.CodecException) {
            if (source === codec) failed(error)
        }
    }

    private companion object {
        const val MIME = MediaFormat.MIMETYPE_VIDEO_AVC
        const val MIN_INPUT = 512 * 1024
        const val MAX_INPUT = 4 * 1024 * 1024
        const val MAX_PENDING = 12
        const val MAX_FAILURES = 3
        const val ASK_FIRST_MS = 2_000L
        const val ASK_LAST_MS = 16_000L
    }
}
