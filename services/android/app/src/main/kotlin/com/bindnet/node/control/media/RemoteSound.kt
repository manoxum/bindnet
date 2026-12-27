package com.bindnet.node.control.media

import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import android.media.MediaCodec
import android.media.MediaFormat
import android.os.Handler
import android.os.HandlerThread
import android.os.Process
import com.bindnet.node.core.control.MediaPacket
import java.nio.ByteBuffer
import java.nio.ByteOrder

/**
 * Som do computador (Opus, 48 kHz estéreo). O que não couber no pouco que o AudioTrack
 * guarda perde-se: um salto é melhor do que o som atrasado em relação à imagem.
 */
class RemoteSound : AutoCloseable {
    private val thread = HandlerThread("bindnet-audio", Process.THREAD_PRIORITY_URGENT_AUDIO).apply { start() }
    private val handler = Handler(thread.looper)
    private var codec: MediaCodec? = null
    private var track: AudioTrack? = null
    private val inputs = ArrayDeque<Int>()
    private val pending = ArrayDeque<MediaPacket>()
    private var broken = false
    private var lastMicros = Long.MIN_VALUE

    fun play(packet: MediaPacket) {
        handler.post {
            if (broken || packet.micros <= lastMicros && lastMicros - packet.micros < REORDER_MICROS) return@post
            lastMicros = packet.micros
            if (codec == null) open()
            pending += packet
            while (pending.size > MAX_PENDING) pending.removeFirst()
            feed()
        }
    }

    override fun close() {
        handler.post {
            release()
            thread.quitSafely()
        }
    }

    private fun open() {
        try {
            val format = MediaFormat.createAudioFormat(MIME, RATE, CHANNELS)
            format.setByteBuffer("csd-0", opusHead())
            format.setByteBuffer("csd-1", nanos(PRE_SKIP * 1_000_000_000L / RATE))
            format.setByteBuffer("csd-2", nanos(SEEK_PRE_ROLL_NANOS))
            val fresh = MediaCodec.createDecoderByType(MIME)
            codec = fresh
            fresh.setCallback(Events(), handler)
            fresh.configure(format, null, null, 0)
            track = newTrack().apply { play() }
            fresh.start()
        } catch (_: Exception) {
            // Sem descodificador ou saída de som: a imagem e o controle continuam.
            broken = true
            release()
        }
    }

    private fun newTrack(): AudioTrack {
        val format = AudioFormat.Builder().setSampleRate(RATE).setEncoding(AudioFormat.ENCODING_PCM_16BIT)
            .setChannelMask(AudioFormat.CHANNEL_OUT_STEREO).build()
        val least = AudioTrack.getMinBufferSize(RATE, AudioFormat.CHANNEL_OUT_STEREO, AudioFormat.ENCODING_PCM_16BIT)
        return AudioTrack.Builder()
            .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_MOVIE).build())
            .setAudioFormat(format)
            .setPerformanceMode(AudioTrack.PERFORMANCE_MODE_LOW_LATENCY)
            .setTransferMode(AudioTrack.MODE_STREAM)
            .setBufferSizeInBytes(maxOf(least, RATE * CHANNELS * 2 * BUFFER_MS / 1000))
            .build()
    }

    /** Cabeçalho de identificação do Opus (RFC 7845), em little-endian. */
    private fun opusHead(): ByteBuffer = ByteBuffer.allocate(19).order(ByteOrder.LITTLE_ENDIAN)
        .put("OpusHead".toByteArray()).put(1).put(CHANNELS.toByte()).putShort(PRE_SKIP.toShort()).putInt(RATE).putShort(0).put(0)
        .apply { flip() }

    private fun nanos(value: Long): ByteBuffer = ByteBuffer.allocate(8).order(ByteOrder.nativeOrder()).putLong(value).apply { flip() }

    private fun feed() {
        val target = codec ?: return
        while (inputs.isNotEmpty() && pending.isNotEmpty()) {
            val packet = pending.removeFirst()
            val index = inputs.removeFirst()
            runCatching {
                target.getInputBuffer(index)?.run {
                    clear()
                    put(packet.data, packet.offset, packet.size)
                }
                target.queueInputBuffer(index, 0, packet.size, packet.micros, 0)
            }
        }
    }

    private fun release() {
        codec?.let { old ->
            codec = null
            runCatching { old.stop() }
            old.release()
        }
        track?.release()
        track = null
        inputs.clear()
        pending.clear()
    }

    private inner class Events : MediaCodec.Callback() {
        override fun onInputBufferAvailable(source: MediaCodec, index: Int) {
            if (source !== codec) return
            inputs += index
            feed()
        }

        override fun onOutputBufferAvailable(source: MediaCodec, index: Int, info: MediaCodec.BufferInfo) {
            if (source !== codec) return
            runCatching {
                source.getOutputBuffer(index)?.let { track?.write(it, info.size, AudioTrack.WRITE_NON_BLOCKING) }
                source.releaseOutputBuffer(index, false)
            }
        }

        override fun onOutputFormatChanged(source: MediaCodec, format: MediaFormat) = Unit

        override fun onError(source: MediaCodec, error: MediaCodec.CodecException) {
            // O pacote seguinte abre outro.
            if (source === codec) release()
        }
    }

    private companion object {
        const val MIME = MediaFormat.MIMETYPE_AUDIO_OPUS
        const val RATE = 48_000
        const val CHANNELS = 2
        const val PRE_SKIP = 312
        const val SEEK_PRE_ROLL_NANOS = 80_000_000L
        const val BUFFER_MS = 80
        const val MAX_PENDING = 8

        /** Só é repetição se for por pouco; um relógio que recomeça do zero não é. */
        const val REORDER_MICROS = 2_000_000L
    }
}
