package com.bindnet.node.ui.vpn

import java.util.Locale

/** Nome do país no idioma do celular; vazio = escolha automática. */
fun countryName(code: String): String =
    if (code.length != 2) "Automático" else Locale("", code).displayCountry.ifEmpty { code }

/** Bandeira em emoji a partir do código de duas letras. */
fun countryFlag(code: String): String =
    if (code.length != 2) "🌐" else code.uppercase().map { String(Character.toChars(0x1F1E6 + (it - 'A'))) }.joinToString("")
