package com.bindnet.node.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import com.bindnet.node.countryFlag
import com.bindnet.node.countryName

/** Folha com os países que o servidor tem agora; o primeiro é automático. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CountryPicker(countries: List<String>, selected: String, dismiss: () -> Unit, pick: (String) -> Unit) = ModalBottomSheet(dismiss) {
    var search by remember { mutableStateOf("") }
    val sorted = remember(countries) { countries.sortedBy(::countryName) }
    val shown = (listOf("") + sorted).filter { countryName(it).contains(search.trim(), ignoreCase = true) }
    Text("Escolher país", Modifier.padding(horizontal = 24.dp), style = MaterialTheme.typography.titleLarge)
    OutlinedTextField(
        search, { search = it }, Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 12.dp),
        placeholder = { Text("Procurar país") }, singleLine = true, shape = MaterialTheme.shapes.medium,
        leadingIcon = { Icon(Icons.Search, null, Modifier.size(20.dp)) },
    )
    LazyColumn(Modifier.padding(horizontal = 12.dp)) {
        items(shown, key = { it }) { code ->
            Row(
                Modifier.fillMaxWidth().clip(MaterialTheme.shapes.medium).clickable { pick(code) }.padding(horizontal = 12.dp, vertical = 14.dp),
                Arrangement.spacedBy(14.dp), Alignment.CenterVertically,
            ) {
                Text(countryFlag(code), style = MaterialTheme.typography.titleLarge)
                Text(countryName(code), Modifier.weight(1f), style = MaterialTheme.typography.bodyLarge)
                if (code == selected) Icon(Icons.Check, "Escolhido", Modifier.size(20.dp), MaterialTheme.colorScheme.primary)
            }
        }
        if (countries.isEmpty()) item {
            Text("O servidor ainda não tem a lista de países; use o automático.", Modifier.padding(12.dp), color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
