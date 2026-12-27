package com.bindnet.node.certificate

import android.content.Context
import com.bindnet.node.core.certificates.PickerLabels
import com.bindnet.node.core.certificates.SettingsLabels

internal const val SETTINGS = "com.android.settings"
private const val PICKER_CODE = "com.android.documentsui"
private const val DOWNLOADS = "com.android.providers.downloads"
internal val PICKERS = setOf("com.google.android.documentsui", PICKER_CODE)

/** Textos das definições; null se este fabricante não tiver os passos conhecidos. */
internal fun settingsLabels(context: Context): SettingsLabels? = runCatching {
    val resources = context.packageManager.getResourcesForApplication(SETTINGS)
    fun label(name: String) = resources.getString(resources.getIdentifier(name, "string", SETTINGS))
    SettingsLabels(
        label("encryption_and_credential_settings_title"), label("credentials_install"),
        label("ca_certificate"), label("certificate_warning_install_anyway"),
    )
}.getOrNull()

/** Textos do seletor; um que falte fica vazio e esse toque não se dá. */
internal fun pickerLabels(context: Context): PickerLabels {
    fun label(app: String, name: String) = runCatching {
        val resources = context.packageManager.getResourcesForApplication(app)
        // O seletor da Google guarda os textos com o nome do pacote original.
        val id = listOf(app, PICKER_CODE).map { resources.getIdentifier(name, "string", it) }.first { it != 0 }
        resources.getString(id)
    }.getOrNull()
    return PickerLabels(PICKERS.firstNotNullOfOrNull { label(it, "drawer_open") }.orEmpty(), label(DOWNLOADS, "root_downloads").orEmpty())
}
