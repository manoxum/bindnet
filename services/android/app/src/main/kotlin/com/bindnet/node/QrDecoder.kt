package com.bindnet.node

import android.graphics.Bitmap
import com.google.zxing.BarcodeFormat
import com.google.zxing.LuminanceSource
import com.google.zxing.MultiFormatReader
import com.google.zxing.Result
import com.journeyapps.barcodescanner.Decoder
import java.nio.ByteBuffer
import zxingcpp.BarcodeReader

/**
 * Lê o QR com o zxing-cpp em vez do ZXing: aguenta a imagem queimada que a
 * câmara dá de um QR branco num ecrã escuro, onde o ZXing não lê nada.
 */
class QrDecoder : Decoder(MultiFormatReader()) {
    private val reader = BarcodeReader(
        BarcodeReader.Options(formats = setOf(BarcodeReader.Format.QR_CODE), tryHarder = true, tryInvert = true, tryDownscale = true),
    )

    override fun decode(source: LuminanceSource): Result? {
        val bitmap = source.toBitmap()
        val text = try {
            reader.read(bitmap).firstNotNullOfOrNull { it.text?.takeIf(String::isNotEmpty) }
        } finally {
            bitmap.recycle()
        }
        return text?.let { Result(it, null, emptyArray(), BarcodeFormat.QR_CODE) }
    }

    /** O bitmap pode ter linhas mais largas do que a imagem: copia-se uma a uma. */
    private fun LuminanceSource.toBitmap(): Bitmap {
        val bitmap = Bitmap.createBitmap(width, height, Bitmap.Config.ALPHA_8)
        val stride = bitmap.rowBytes
        val pixels = matrix
        val rows = if (stride == width) pixels else ByteArray(stride * height).also {
            for (row in 0 until height) pixels.copyInto(it, row * stride, row * width, (row + 1) * width)
        }
        bitmap.copyPixelsFromBuffer(ByteBuffer.wrap(rows))
        return bitmap
    }
}
