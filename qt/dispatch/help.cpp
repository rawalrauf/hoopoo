#include "dispatch/registry.h"
#include <algorithm>
#include <iostream>
#include <vector>

namespace dispatch {

namespace {

struct TableRow {
    std::string command;
    std::string rest;
};

void printCommandTable(std::ostream &out, const std::vector<TableRow> &rows) {
    for (const TableRow &row : rows) {
        if (row.command.empty()) {
            continue;
        }
        out << " " << row.command << " :\n";
        out << " " << row.rest << "\n\n";
    }
}

void printAliasTable(std::ostream &out, const std::vector<TableRow> &rows) {
    std::size_t maxWidth = 0;
    for (const TableRow &row : rows) {
        if (row.command.empty()) {
            continue;
        }
        if (row.command.size() > maxWidth) {
            maxWidth = row.command.size();
        }
    }
    for (const TableRow &row : rows) {
        if (row.command.empty()) {
            continue;
        }
        std::string padded = row.command;
        padded.append(maxWidth - padded.size(), ' ');
        out << "  " << padded << "  " << row.rest << "\n";
    }
}

std::vector<std::string> pipeValuesAsLines(const std::string &values) {
    std::vector<std::string> lines;
    std::size_t start = 0;
    while (start <= values.size()) {
        std::size_t bar = values.find('|', start);
        std::string part = values.substr(start, bar == std::string::npos ? std::string::npos : bar - start);
        if (!part.empty() && part.front() == ' ') {
            part.erase(part.begin());
        }
        if (!part.empty() && part.back() == ' ') {
            part.pop_back();
        }
        if (!part.empty()) {
            lines.push_back(part);
        }
        if (bar == std::string::npos) {
            break;
        }
        start = bar + 1;
    }
    return lines;
}

std::string capitalizeFirst(const std::string &value) {
    if (value.empty()) {
        return value;
    }
    std::string out = value;
    if (out[0] >= 'a' && out[0] <= 'z') {
        out[0] = static_cast<char>(out[0] - 'a' + 'A');
    }
    return out;
}

std::string markdownEscape(const std::string &value) {
    std::string out;
    out.reserve(value.size());
    for (char ch : value) {
        if (ch == '|') {
            out += "\\|";
        } else {
            out.push_back(ch);
        }
    }
    return out;
}

}

void Registry::showMainHelp() const {
    std::cout << "Hoopoo Qt overlays\n\n"
              << "Usage:\n"
              << "  hoopoo-qt <command> [args...]\n"
              << "  hoopoo-qt commands [--all] [--json] [--markdown] [--check]\n";
    if (!groupDescriptions_.empty()) {
        std::cout << "  hoopoo-qt <group> --help\n"
                  << "  hoopoo-qt <group> <command> --help\n";
    }
    std::cout << "\nCommands:\n";
    const std::vector<const Command *> keys = sortedKeys(false);
    std::size_t maxWidth = 0;
    for (const Command *command : keys) {
        if (command->spec.usage.size() > maxWidth) {
            maxWidth = command->spec.usage.size();
        }
    }
    for (const Command *command : keys) {
        std::string padded = command->spec.usage;
        padded.append(maxWidth - padded.size(), ' ');
        std::cout << "  " << padded << "  " << command->spec.summary << "\n";
    }
    if (!groupDescriptions_.empty()) {
        std::cout << "\nGroups:\n";
        for (const auto &entry : groupDescriptions_) {
            std::string padded = entry.first;
            if (padded.size() < 14) {
                padded.append(14 - padded.size(), ' ');
            }
            std::cout << "  " << padded << " " << entry.second << "\n";
        }
    }
    std::cout << "\nDiscovery:\n"
              << "  hoopoo-qt commands            List all commands\n"
              << "  hoopoo-qt commands --all      Include commands explicitly marked hidden\n"
              << "  hoopoo-qt commands --json     Machine-readable command list\n"
              << "  hoopoo-qt commands --check    Validate command metadata and routes\n";
}

void Registry::showCommandsUsage(std::ostream &out) const {
    out << "Usage:\n"
        << "  hoopoo-qt commands [--all] [--json] [--markdown] [--check]\n\n"
        << "List commands known to the hoopoo-qt dispatcher.\n\n"
        << "Options:\n"
        << "  --all       Include commands explicitly marked hidden\n"
        << "  --json      Emit machine-readable JSON\n"
        << "  --markdown  Emit a Markdown command table\n"
        << "  --check     Validate command metadata and route collisions\n";
}

void Registry::showCommands(bool includeAll) const {
    if (includeAll) {
        std::cout << "Hoopoo Qt commands (all):\n";
    } else {
        std::cout << "Hoopoo Qt commands:\n";
    }

    std::vector<TableRow> rows;
    for (const Command *command : sortedKeys(includeAll)) {
        rows.push_back({command->spec.usage, command->spec.summary});
    }
    printCommandTable(std::cout, rows);

    struct AliasRow {
        std::string alias;
        std::string route;
    };
    std::vector<AliasRow> aliasRows;
    for (const auto &entry : routeIsAlias_) {
        const auto commandIt = routeToKey_.find(entry.first);
        if (commandIt == routeToKey_.end()) {
            continue;
        }
        const Command *command = commandIt->second;
        if (!includeAll && command->spec.hidden) {
            continue;
        }
        aliasRows.push_back({entry.first, command->spec.route});
    }
    if (!aliasRows.empty()) {
        std::sort(aliasRows.begin(), aliasRows.end(), [](const AliasRow &a, const AliasRow &b) {
            return a.alias + "\t" + a.route < b.alias + "\t" + b.route;
        });
        std::vector<TableRow> table;
        for (const AliasRow &row : aliasRows) {
            table.push_back({row.alias, row.route});
        }
        std::cout << "\nAliases:\n";
        printAliasTable(std::cout, table);
    }
}

void Registry::showCommandsMarkdown(bool includeAll) const {
    std::cout << "| Command | Binary | Summary |\n";
    std::cout << "| --- | --- | --- |\n";
    for (const Command *command : sortedKeys(includeAll)) {
        std::cout << "| `" << markdownEscape(command->spec.usage) << "` | `"
                  << markdownEscape(command->spec.key) << "` | "
                  << markdownEscape(command->spec.summary) << " |\n";
    }
}

int Registry::showCommandsCheck() const {
    int failures = 0;
    for (const std::string &collision : collisions_) {
        std::cerr << "Route collision: " << collision << "\n";
        ++failures;
    }
    for (const Command &command : commands_) {
        if (!command.spec.hasSummary) {
            std::cerr << "Missing metadata summary: " << command.spec.key << "\n";
            ++failures;
        }
        for (const std::string &metadataError : command.spec.metadataErrors) {
            if (metadataError.empty()) {
                continue;
            }
            std::cerr << "Invalid metadata in " << command.spec.key << ": " << metadataError << "\n";
            ++failures;
        }
    }
    if (failures > 0) {
        std::cerr << "Command metadata check failed (" << failures << " issues)\n";
        return 1;
    }
    std::cout << "Command metadata check passed (" << commands_.size() << " commands)\n";
    return 0;
}

void Registry::showGroupHelp(const std::string &group, bool includeAll) const {
    const auto description = groupDescriptions_.find(group);
    if (description != groupDescriptions_.end() && !description->second.empty()) {
        std::cout << capitalizeFirst(group) << " commands \xE2\x80\x94 " << description->second << ":\n";
    } else {
        std::cout << capitalizeFirst(group) << " commands:\n";
    }

    std::vector<TableRow> rows;
    for (const Command *command : sortedGroupKeys(group, includeAll)) {
        rows.push_back({usageForGroup(command->spec, group), command->spec.summary});
    }
    if (!rows.empty()) {
        printCommandTable(std::cout, rows);
    } else {
        std::cout << "  No documented commands found. Try: hoopoo-qt commands --all\n";
    }
}

bool Registry::showPrefixHelp(const std::string &prefix) const {
    const std::string prefixWithSpace = prefix + " ";
    std::vector<TableRow> rows;
    for (const Command *command : sortedKeys(false)) {
        if (command->spec.usage.rfind(prefixWithSpace, 0) == 0) {
            rows.push_back({command->spec.usage, command->spec.summary});
        }
    }
    if (rows.empty()) {
        return false;
    }
    const std::string label = "hoopoo-qt ";
    std::string display = prefix;
    if (display.rfind(label, 0) == 0) {
        display = display.substr(label.size());
    }
    std::cout << display << " commands:\n";
    printCommandTable(std::cout, rows);
    return true;
}

namespace {

void showRelatedCommands(const Registry &registry, const Command *command) {
    if (!command->spec.name.empty()) {
        return;
    }
    const std::string group = command->spec.group;
    std::vector<TableRow> rows;
    for (const Command *child : registry.sortedGroupKeys(group, false)) {
        if (child->spec.key == command->spec.key) {
            continue;
        }
        rows.push_back({usageForGroup(child->spec, group), child->spec.summary});
    }
    if (!rows.empty()) {
        std::cout << "\nRelated commands:\n";
        printCommandTable(std::cout, rows);
    }
}

}

void Registry::showCommandHelp(const Command *command) const {
    std::cout << "Usage:\n";
    std::cout << "  " << command->spec.usage << "\n";
    std::cout << "\n";
    std::cout << command->spec.summary << "\n";

    if (!command->spec.args.empty()) {
        std::cout << "\nArguments:\n";
        std::cout << "  " << command->spec.args << "\n";
    }

    if (!command->spec.examples.empty()) {
        std::cout << "\nExamples:\n";
        for (const std::string &example : pipeValuesAsLines(command->spec.examples)) {
            std::cout << "  " << example << "\n";
        }
    }

    std::string aliases;
    for (const std::string &alias : command->spec.aliasRoutes) {
        if (!aliases.empty()) {
            aliases += "|";
        }
        aliases += alias;
    }
    if (!aliases.empty()) {
        std::cout << "\nAliases:\n";
        for (const std::string &alias : pipeValuesAsLines(aliases)) {
            std::cout << "  " << alias << "\n";
        }
    }

    std::cout << "\nBinary:\n";
    std::cout << "  " << command->spec.key << "\n";

    if (command->spec.fallbackRoute != command->spec.route) {
        std::cout << "\nFilename route:\n";
        std::cout << "  " << command->spec.fallbackRoute << "\n";
    }

    showRelatedCommands(*this, command);
}

}
