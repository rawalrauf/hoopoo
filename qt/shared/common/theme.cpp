#include "theme.h"
#include <QFile>
#include <QTextStream>
#include <QDir>
#include <QRegularExpression>
#include <QProcess>

QString Theme::fontFamily() {
    QProcess process;
    process.start("hoopoo", QStringList() << "font" << "current");
    process.waitForFinished();
    QString font = process.readAllStandardOutput().trimmed();
    return font.isEmpty() ? "monospace" : font;
}

QString Theme::readValue(const QString &section, const QString &key) {
    QString configPath = QDir::homePath() + "/.config/hoopoo/current/theme/qt.toml";
    QFile file(configPath);
    
    if (!file.open(QIODevice::ReadOnly | QIODevice::Text)) {
        return "";
    }
    
    QTextStream in(&file);
    QString currentSection = "";
    QRegularExpression sectionRe("^\\[([^\\]]+)\\]");
    QRegularExpression keyRe(QString("^%1\\s*=\\s*[\"']?([^\"'\\n]+)[\"']?").arg(key));
    
    while (!in.atEnd()) {
        QString line = in.readLine().trimmed();
        
        // Skip comments and empty lines
        if (line.isEmpty() || line.startsWith("#")) {
            continue;
        }
        
        // Check for section header
        QRegularExpressionMatch sectionMatch = sectionRe.match(line);
        if (sectionMatch.hasMatch()) {
            currentSection = sectionMatch.captured(1);
            continue;
        }
        
        // Check for key in current section
        if (currentSection == section) {
            QRegularExpressionMatch keyMatch = keyRe.match(line);
            if (keyMatch.hasMatch()) {
                return keyMatch.captured(1).trimmed();
            }
        }
    }
    
    return "";
}

QString Theme::background() {
    QString color = readValue("colors", "background");
    return color.isEmpty() ? "#121212" : color;
}

QString Theme::foreground() {
    QString color = readValue("colors", "foreground");
    return color.isEmpty() ? "#bebebe" : color;
}

QString Theme::accent() {
    QString color = readValue("colors", "accent");
    return color.isEmpty() ? "#e68e0d" : color;
}

QString Theme::cursor() {
    QString color = readValue("colors", "cursor");
    return color.isEmpty() ? "#ffffff" : color;
}

QString Theme::selectionBackground() {
    QString color = readValue("colors", "selection_background");
    return color.isEmpty() ? "#515151" : color;
}

QString Theme::selectionForeground() {
    QString color = readValue("colors", "selection_foreground");
    return color.isEmpty() ? "#bebebe" : color;
}

QString Theme::color0() {
    QString color = readValue("colors", "color0");
    return color.isEmpty() ? "#000000" : color;
}

QString Theme::color1() {
    QString color = readValue("colors", "color1");
    return color.isEmpty() ? "#ff0000" : color;
}

QString Theme::color2() {
    QString color = readValue("colors", "color2");
    return color.isEmpty() ? "#00ff00" : color;
}

QString Theme::color3() {
    QString color = readValue("colors", "color3");
    return color.isEmpty() ? "#ffff00" : color;
}

QString Theme::color4() {
    QString color = readValue("colors", "color4");
    return color.isEmpty() ? "#0000ff" : color;
}

QString Theme::color5() {
    QString color = readValue("colors", "color5");
    return color.isEmpty() ? "#ff00ff" : color;
}

QString Theme::color6() {
    QString color = readValue("colors", "color6");
    return color.isEmpty() ? "#00ffff" : color;
}

QString Theme::color7() {
    QString color = readValue("colors", "color7");
    return color.isEmpty() ? "#ffffff" : color;
}

QString Theme::color8() {
    QString color = readValue("colors", "color8");
    return color.isEmpty() ? "#808080" : color;
}

QString Theme::color9() {
    QString color = readValue("colors", "color9");
    return color.isEmpty() ? "#ff0000" : color;
}

QString Theme::color10() {
    QString color = readValue("colors", "color10");
    return color.isEmpty() ? "#00ff00" : color;
}

QString Theme::color11() {
    QString color = readValue("colors", "color11");
    return color.isEmpty() ? "#ffff00" : color;
}

QString Theme::color12() {
    QString color = readValue("colors", "color12");
    return color.isEmpty() ? "#0000ff" : color;
}

QString Theme::color13() {
    QString color = readValue("colors", "color13");
    return color.isEmpty() ? "#ff00ff" : color;
}

QString Theme::color14() {
    QString color = readValue("colors", "color14");
    return color.isEmpty() ? "#00ffff" : color;
}

QString Theme::color15() {
    QString color = readValue("colors", "color15");
    return color.isEmpty() ? "#ffffff" : color;
}
