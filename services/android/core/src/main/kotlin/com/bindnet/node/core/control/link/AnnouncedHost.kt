package com.bindnet.node.core.control.link

import java.net.InetAddress

private val address = Regex("^[0-9]{1,3}(\\.[0-9]{1,3}){3}$|^[0-9a-fA-F:]*:[0-9a-fA-F:.]*$")

/** Só endereços literais, com ou sem porta; o próprio celular não conta. */
internal fun announcedHost(value: String): String? {
    val host = when {
        value.startsWith('[') -> value.substringAfter('[').substringBefore(']')
        value.count { it == ':' } == 1 -> value.substringBefore(':')
        else -> value
    }
    if (!address.matches(host)) return null
    return host.takeUnless { runCatching { InetAddress.getByName(it) }.getOrNull()?.let { ip -> ip.isLoopbackAddress || ip.isAnyLocalAddress } ?: true }
}
