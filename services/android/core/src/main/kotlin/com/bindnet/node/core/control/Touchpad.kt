package com.bindnet.node.core.control

import kotlin.math.abs
import kotlin.math.hypot

/** Um dedo no ecrã, em dp. */
data class Finger(val id: Long, val x: Float, val y: Float)

/** Interpreta os dedos; o tempo é o dos eventos, em ms. */
interface TouchReader {
    /** Os dedos que estão no ecrã agora (nenhum = levantou o último). */
    fun update(fingers: List<Finger>, now: Long)

    /** Passou o tempo dado por nextTick. */
    fun tick(now: Long)

    /** Quando voltar a chamar tick, mesmo sem eventos; null se não for preciso. */
    val nextTick: Long?
}

/** O que os gestos fazem no computador. */
interface PadOutput {
    fun move(dx: Float, dy: Float)
    fun scroll(dx: Int, dy: Int)
    fun button(code: Int, down: Boolean)

    /** Começou a arrastar: o celular vibra. */
    fun grabbed()
}

/**
 * Touchpad: um dedo move, toque = clique, dois dedos = rolar ou clique direito, manter
 * ou tocar e voltar a tocar = arrastar. O clique segue logo ao levantar; só largar o
 * botão espera um instante, para um segundo toque poder continuar a arrastar.
 */
class Touchpad(private val out: PadOutput) : TouchReader {
    private var last = emptyList<Finger>()
    private var lastAt = 0L
    private var startedAt = 0L
    private var most = 0
    private var travelX = 0f
    private var travelY = 0f
    private var moved = false
    private var dragging = false
    private var releaseAt: Long? = null
    /** O dedo voltou antes de o botão ser largado. */
    private var again = false
    private var restX = 0f
    private var restY = 0f

    override val nextTick: Long?
        get() = releaseAt ?: if (last.size == 1 && most == 1 && !moved && !dragging) startedAt + HOLD_MS else null

    override fun tick(now: Long) {
        val release = releaseAt
        if (release != null) {
            if (now >= release) letGo()
        } else if (now >= (nextTick ?: return)) {
            if (!again) out.button(Keys.LEFT_BUTTON, true)
            grab()
        }
    }

    override fun update(fingers: List<Finger>, now: Long) {
        tick(now)
        if (last.isEmpty() && fingers.isNotEmpty()) begin(now)
        most = maxOf(most, fingers.size)
        val common = fingers.mapNotNull { finger -> last.firstOrNull { it.id == finger.id }?.let { it to finger } }
        if (common.isNotEmpty() && fingers.size == last.size) follow(common, now)
        if (fingers.isEmpty() && last.isNotEmpty()) end(now)
        last = fingers
        lastAt = now
    }

    private fun begin(now: Long) {
        startedAt = now
        most = 0
        travelX = 0f
        travelY = 0f
        moved = false
        again = releaseAt != null
        releaseAt = null
    }

    private fun follow(common: List<Pair<Finger, Finger>>, now: Long) {
        val dx = common.map { (from, to) -> to.x - from.x }.average().toFloat()
        val dy = common.map { (from, to) -> to.y - from.y }.average().toFloat()
        if (!moved) {
            travelX += dx
            travelY += dy
            if (hypot(travelX, travelY) < SLOP_DP) return
            moved = true
            if (again && most == 1) grab()
            return
        }
        if (most == 1 || dragging) {
            val gain = gain(hypot(dx, dy) / maxOf(1, now - lastAt))
            if (dx != 0f || dy != 0f) out.move(dx * gain, dy * gain)
        } else if (common.size == 2) scroll(dx, dy)
    }

    /** O conteúdo segue os dedos: arrastar para baixo sobe a página. */
    private fun scroll(dx: Float, dy: Float) {
        restX -= dx * SCROLL_PER_DP
        restY -= dy * SCROLL_PER_DP
        val x = restX.toInt()
        val y = restY.toInt()
        if (abs(x) + abs(y) < SCROLL_MIN) return
        restX -= x
        restY -= y
        out.scroll(x, y)
    }

    private fun end(now: Long) {
        restX = 0f
        restY = 0f
        if (dragging) return letGo()
        if (again) letGo()
        if (moved || now - startedAt > TAP_MS) return
        if (most == 1) {
            out.button(Keys.LEFT_BUTTON, true)
            releaseAt = now + RELEASE_MS
        } else if (most == 2) {
            out.button(Keys.RIGHT_BUTTON, true)
            out.button(Keys.RIGHT_BUTTON, false)
        }
    }

    private fun grab() {
        dragging = true
        out.grabbed()
    }

    private fun letGo() {
        out.button(Keys.LEFT_BUTTON, false)
        dragging = false
        again = false
        releaseAt = null
    }

    private companion object {
        const val SLOP_DP = 5f
        const val TAP_MS = 250L
        const val HOLD_MS = 450L
        const val RELEASE_MS = 180L
        const val SCROLL_PER_DP = 5f
        const val SCROLL_MIN = 10

        /** Devagar é preciso; depressa atravessa o ecrã. Velocidade em dp por ms. */
        fun gain(speed: Float): Float = 1f + 2.2f * ((speed - 0.1f) / 1.4f).coerceIn(0f, 1f)
    }
}
