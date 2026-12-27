package com.bindnet.node.core.control.picture

/**
 * Onde fica a imagem do computador na área do ecrã (mesma unidade para as duas), com
 * a aproximação feita com dois dedos. A imagem inteira cabe sempre com zoom 1.
 */
data class PictureFrame(
    val areaWidth: Float,
    val areaHeight: Float,
    val width: Float,
    val height: Float,
    val zoom: Float = 1f,
    /** Desvio do centro da imagem em relação ao centro da área. */
    val panX: Float = 0f,
    val panY: Float = 0f,
) {
    private val fit: Float get() = if (width <= 0 || height <= 0) 0f else minOf(areaWidth / width, areaHeight / height)
    val shownWidth: Float get() = width * fit * zoom
    val shownHeight: Float get() = height * fit * zoom
    val left: Float get() = (areaWidth - shownWidth) / 2 + panX
    val top: Float get() = (areaHeight - shownHeight) / 2 + panY

    /** Ponto da área como parte (0 a 1) da imagem; fora dela conta a borda. */
    fun share(x: Float, y: Float): Pair<Float, Float> =
        if (shownWidth <= 0 || shownHeight <= 0) 0f to 0f
        else ((x - left) / shownWidth).coerceIn(0f, 1f) to ((y - top) / shownHeight).coerceIn(0f, 1f)

    /** Aproxima à volta de (x, y), que fica debaixo dos dedos, e desloca. */
    fun zoomed(x: Float, y: Float, scale: Float, dx: Float, dy: Float): PictureFrame {
        val next = (zoom * scale).coerceIn(1f, MAX_ZOOM)
        val factor = next / zoom
        val fromX = x - dx - areaWidth / 2
        val fromY = y - dy - areaHeight / 2
        return copy(zoom = next, panX = fromX - (fromX - panX) * factor + dx, panY = fromY - (fromY - panY) * factor + dy).clamped()
    }

    /** Sem deixar a imagem fugir da área (+ 0f: sem -0,0, que contaria como mudança). */
    fun clamped(): PictureFrame {
        val x = maxOf(0f, (shownWidth - areaWidth) / 2)
        val y = maxOf(0f, (shownHeight - areaHeight) / 2)
        return copy(panX = panX.coerceIn(-x, x) + 0f, panY = panY.coerceIn(-y, y) + 0f)
    }

    private companion object {
        const val MAX_ZOOM = 6f
    }
}
