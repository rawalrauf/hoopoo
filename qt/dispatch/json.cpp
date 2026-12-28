#include "dispatch/registry.h"
#include <cstdio>
#include <iostream>
#include <set>
#include <vector>

namespace dispatch {

namespace {

std::string trimSpaces(const std::string &value) {
    std::size_t start = 0;
    while (start < value.size() && value[start] == ' ') {
        ++start;
    }
    std::size_t end = value.size();
    while (end > start && value[end - 1] == ' ') {
        --end;
    }
    return value.substr(start, end - start);
}

std::vector<std::string> splitPipeTrimmed(const std::string &raw) {
    std::vector<std::string> values;
    std::size_t start = 0;
    while (start <= raw.size()) {
        const std::size_t bar = raw.find('|', start);
        const std::string part = trimSpaces(raw.substr(start, bar == std::string::npos ? std::string::npos : bar - start));
        if (!part.empty()) {
            values.push_back(part);
        }
        if (bar == std::string::npos) {
            break;
        }
        start = bar + 1;
    }
    return values;
}

std::string jsonString(const std::string &value) {
    std::string out = "\"";
    for (unsigned char ch : value) {
        switch (ch) {
            case '"': out += "\\\""; break;
            case '\\': out += "\\\\"; break;
            case '\n': out += "\\n"; break;
            case '\r': out += "\\r"; break;
            case '\t': out += "\\t"; break;
            default:
                if (ch < 0x20) {
                    char buffer[7];
                    std::snprintf(buffer, sizeof(buffer), "\\u%04x", ch);
                    out += buffer;
                } else {
                    out.push_back(static_cast<char>(ch));
                }
        }
    }
    out += '"';
    return out;
}

std::string indent(int level) {
    return std::string(level * 2, ' ');
}

void printStringArray(std::ostream &out, const std::vector<std::string> &values, int level, bool trailingComma) {
    if (values.empty()) {
        out << "[]" << (trailingComma ? "," : "") << "\n";
        return;
    }
    out << "[\n";
    for (std::size_t i = 0; i < values.size(); ++i) {
        out << indent(level + 1) << jsonString(values[i]);
        if (i + 1 < values.size()) {
            out << ",";
        }
        out << "\n";
    }
    out << indent(level) << "]" << (trailingComma ? "," : "") << "\n";
}

void printRecord(std::ostream &out, const Command &command, int level) {
    const Spec &spec = command.spec;
    const std::vector<std::string> examples = splitPipeTrimmed(spec.examples);

    std::string joinedAliases;
    for (const std::string &alias : spec.aliasRoutes) {
        if (!joinedAliases.empty()) {
            joinedAliases += "|";
        }
        joinedAliases += alias;
    }
    const std::vector<std::string> aliases = splitPipeTrimmed(joinedAliases);

    std::set<std::string> routeSet;
    routeSet.insert(spec.route);
    routeSet.insert(spec.fallbackRoute);
    for (const std::string &alias : aliases) {
        routeSet.insert(alias);
    }
    const std::vector<std::string> routes(routeSet.begin(), routeSet.end());

    out << "{\n";
    out << indent(level + 1) << "\"route\": " << jsonString(spec.route) << ",\n";
    out << indent(level + 1) << "\"binary\": " << jsonString(spec.key) << ",\n";
    out << indent(level + 1) << "\"group\": " << jsonString(spec.group) << ",\n";
    out << indent(level + 1) << "\"name\": " << jsonString(spec.name) << ",\n";
    out << indent(level + 1) << "\"summary\": " << jsonString(spec.summary) << ",\n";
    out << indent(level + 1) << "\"requires_sudo\": " << (spec.requiresSudo ? "true" : "false") << ",\n";
    out << indent(level + 1) << "\"hidden\": " << (spec.hidden ? "true" : "false") << ",\n";
    out << indent(level + 1) << "\"args\": " << jsonString(spec.args) << ",\n";
    out << indent(level + 1) << "\"examples\": ";
    printStringArray(out, examples, level + 1, true);
    out << indent(level + 1) << "\"aliases\": ";
    printStringArray(out, aliases, level + 1, true);
    out << indent(level + 1) << "\"filename_route\": " << jsonString(spec.fallbackRoute) << ",\n";
    out << indent(level + 1) << "\"routes\": ";
    printStringArray(out, routes, level + 1, false);
    out << indent(level) << "}";
}

}

void Registry::showCommandsJSON(bool includeAll) const {
    const std::vector<const Command *> keys = sortedKeys(includeAll);
    std::cout << "{\n";
    std::cout << "  \"ok\": true,\n";
    std::cout << "  \"commands\": [\n";
    for (std::size_t i = 0; i < keys.size(); ++i) {
        std::cout << "    ";
        printRecord(std::cout, *keys[i], 2);
        if (i + 1 < keys.size()) {
            std::cout << ",";
        }
        std::cout << "\n";
    }
    std::cout << "  ]\n";
    std::cout << "}\n";
}

void Registry::showCommandJSON(const Command *command) const {
    std::cout << "{\n";
    std::cout << "  \"ok\": true,\n";
    std::cout << "  \"command\": ";
    printRecord(std::cout, *command, 1);
    std::cout << "\n";
    std::cout << "}\n";
}

}
