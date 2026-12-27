package com.bindnet.node.core.control.link

import com.bindnet.node.core.control.Frame
import com.bindnet.node.core.control.Greeting

/** Um canal ligado, como se mostra a quem usa. */
data class LinkInfo(val medium: Medium, val host: String, val millis: Double?, val active: Boolean)

/** O que chega do computador; chamado nas threads dos canais. */
interface ControlListener {
    /** Entrou, saiu ou mudou de medida um canal. */
    fun onLinks(links: List<LinkInfo>)
    fun onGreeting(greeting: Greeting)
    fun onFrame(frame: Frame)
}
