package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame

/**
 * O que espera para sair num canal. Com o canal ocupado, movimentos seguidos juntam-se
 * num só (e do ponteiro fica o último): o atraso nunca se acumula.
 */
internal class SendQueue {
    private val frames = ArrayDeque<Frame>()
    private var finishing = false
    private var closed = false
    private val lock = Object()

    fun push(frame: Frame): Unit = synchronized(lock) {
        if (finishing || closed) return
        val last = frames.lastOrNull()
        when {
            last?.kind != frame.kind -> frames.addLast(frame)
            frame.kind == Frame.MOTION -> frames[frames.lastIndex] = last.plus(frame)
            frame.kind == Frame.POINTER -> frames[frames.lastIndex] = frame
            else -> frames.addLast(frame)
        }
        lock.notifyAll()
    }

    /** Espera pela próxima moldura; null quando acabou. */
    fun take(): Frame? = synchronized(lock) {
        while (frames.isEmpty() && !finishing && !closed) lock.wait()
        if (closed) null else frames.removeFirstOrNull()
    }

    /** Sai o que já cá está e mais nada. */
    fun finish() = synchronized(lock) {
        finishing = true
        lock.notifyAll()
    }

    fun close() = synchronized(lock) {
        closed = true
        lock.notifyAll()
    }
}
