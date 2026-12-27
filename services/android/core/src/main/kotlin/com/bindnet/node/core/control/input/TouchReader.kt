package com.bindnet.node.core.control.input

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
