package com.bindnet.node.control.media

import android.media.MediaCodec
import android.media.MediaFormat

/** Chegam na thread do descodificador; as de um já fechado ignoram-se. */
internal class DecoderEvents(
    private val current: () -> MediaCodec?,
    private val onInput: (Int) -> Unit,
    private val onFrame: () -> Unit,
    private val onFailure: (Exception) -> Unit,
) : MediaCodec.Callback() {
    override fun onInputBufferAvailable(source: MediaCodec, index: Int) {
        if (source !== current()) return
        onInput(index)
    }

    override fun onOutputBufferAvailable(source: MediaCodec, index: Int, info: MediaCodec.BufferInfo) {
        if (source !== current()) return
        onFrame()
        runCatching { source.releaseOutputBuffer(index, true) }
    }

    override fun onOutputFormatChanged(source: MediaCodec, format: MediaFormat) = Unit

    override fun onError(source: MediaCodec, error: MediaCodec.CodecException) {
        if (source === current()) onFailure(error)
    }
}
