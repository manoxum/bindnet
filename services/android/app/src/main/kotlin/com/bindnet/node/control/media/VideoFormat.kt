package com.bindnet.node.control.media

import android.media.MediaFormat
import com.bindnet.node.core.control.MediaPacket
import com.bindnet.node.core.control.picture.AnnexB
import java.nio.ByteBuffer

internal const val VIDEO_MIME = MediaFormat.MIMETYPE_VIDEO_AVC
private const val MIN_INPUT = 512 * 1024
private const val MAX_INPUT = 4 * 1024 * 1024

/** O que se pede ao descodificador para a primeira imagem-chave. */
internal fun videoFormat(first: MediaPacket, width: Int, height: Int): MediaFormat {
    val format = MediaFormat.createVideoFormat(VIDEO_MIME, width, height)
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
    return format
}
