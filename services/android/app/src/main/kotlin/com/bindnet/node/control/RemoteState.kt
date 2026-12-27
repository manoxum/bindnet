package com.bindnet.node.control

import com.bindnet.node.control.media.ViewState
import com.bindnet.node.core.control.Greeting
import com.bindnet.node.core.control.input.Hold
import com.bindnet.node.core.control.link.LinkInfo

/** O que o ecrã de controle mostra. */
data class RemoteState(
    val links: List<LinkInfo> = emptyList(),
    val computer: Greeting? = null,
    val modifiers: Map<Int, Hold> = emptyMap(),
    /** Este celular usa o rato e o teclado do computador; sem isto só pode ser monitor. */
    val controls: Boolean = false,
    /** O acordo inclui ver o ecrã. */
    val screen: Boolean = false,
    /** O acordo deixou de valer. */
    val over: Boolean = false,
    val viewing: Boolean = false,
    val view: ViewState = ViewState(),
) {
    val link: LinkInfo? get() = links.firstOrNull { it.active }
}
