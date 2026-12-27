package com.bindnet.node.core.control.input

import kotlin.math.hypot

/** O que o toque direto faz na imagem do computador; posições em dp na área do toque. */
interface DirectOutput {
    fun point(x: Float, y: Float)
    fun button(code: Int, down: Boolean)

    /** Dois dedos: aproxima e desloca a imagem só neste celular. */
    fun zoom(x: Float, y: Float, scale: Float, dx: Float, dy: Float)

    fun grabbed()
}

/** Toque direto na imagem: toque = clique ali, manter = clique direito, mover = arrastar. */
class DirectTouch(private val out: DirectOutput) : TouchReader {
    private var last = emptyList<Finger>()
    private var start: Finger? = null
    private var startedAt = 0L
    private var most = 0
    private var dragging = false
    private var used = false

    override val nextTick: Long? get() = if (last.size == 1 && most == 1 && !dragging && !used) startedAt + HOLD_MS else null

    override fun tick(now: Long) {
        if (now < (nextTick ?: return)) return
        val at = start ?: return
        used = true
        out.point(at.x, at.y)
        click(Keys.RIGHT_BUTTON)
        out.grabbed()
    }

    override fun update(fingers: List<Finger>, now: Long) {
        tick(now)
        if (last.isEmpty() && fingers.isNotEmpty()) {
            start = fingers.first()
            startedAt = now
            most = 0
            used = false
        }
        most = maxOf(most, fingers.size)
        when {
            fingers.isEmpty() -> end()
            dragging -> fingers.firstOrNull { it.id == start?.id }?.let { out.point(it.x, it.y) }
            most > 1 -> pinch(fingers)
            !used -> maybeDrag(fingers.first())
        }
        last = fingers
    }

    private fun maybeDrag(finger: Finger) {
        val from = start ?: return
        if (hypot(finger.x - from.x, finger.y - from.y) < SLOP_DP) return
        dragging = true
        out.point(from.x, from.y)
        out.button(Keys.LEFT_BUTTON, true)
        out.point(finger.x, finger.y)
    }

    private fun pinch(fingers: List<Finger>) {
        if (fingers.size != 2 || last.size != 2 || fingers.map { it.id } != last.map { it.id }) return
        val (a, b) = fingers
        val (c, d) = last
        val before = hypot(c.x - d.x, c.y - d.y)
        val scale = if (before < 1) 1f else hypot(a.x - b.x, a.y - b.y) / before
        val x = (a.x + b.x) / 2
        val y = (a.y + b.y) / 2
        out.zoom(x, y, scale, x - (c.x + d.x) / 2, y - (c.y + d.y) / 2)
    }

    private fun end() {
        val at = start ?: return
        if (dragging) out.button(Keys.LEFT_BUTTON, false)
        else if (most == 1 && !used) {
            out.point(at.x, at.y)
            click(Keys.LEFT_BUTTON)
        }
        dragging = false
        start = null
    }

    private fun click(code: Int) {
        out.button(code, true)
        out.button(code, false)
    }

    private companion object {
        const val SLOP_DP = 8f
        const val HOLD_MS = 500L
    }
}
