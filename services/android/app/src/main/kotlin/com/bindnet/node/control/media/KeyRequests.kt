package com.bindnet.node.control.media

import android.os.SystemClock

/** Pede uma imagem-chave quando ela tarda, cada vez mais espaçado. */
internal class KeyRequests(private val askKeyFrame: () -> Unit) {
    private var askAt = 0L
    private var askEvery = ASK_FIRST_MS

    /** Chegou uma imagem-chave: a próxima falta volta a contar do início. */
    fun arrived() {
        askEvery = ASK_FIRST_MS
        askAt = 0
    }

    fun askIfLate(waitingKey: Boolean) {
        if (!waitingKey) return
        val now = SystemClock.uptimeMillis()
        if (askAt == 0L) askAt = now + askEvery
        if (now < askAt) return
        askEvery = minOf(askEvery * 2, ASK_LAST_MS)
        askAt = now + askEvery
        askKeyFrame()
    }

    private companion object {
        const val ASK_FIRST_MS = 2_000L
        const val ASK_LAST_MS = 16_000L
    }
}
