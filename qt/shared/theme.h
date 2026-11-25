#ifndef THEME_H
#define THEME_H

#include <QString>

class Theme {
public:
    // Font
    static QString fontFamily();
    
    // Core colors
    static QString background();
    static QString foreground();
    static QString accent();
    static QString cursor();
    static QString selectionBackground();
    static QString selectionForeground();
    
    // Terminal colors (color0-15)
    static QString color0();
    static QString color1();
    static QString color2();
    static QString color3();
    static QString color4();
    static QString color5();
    static QString color6();
    static QString color7();
    static QString color8();
    static QString color9();
    static QString color10();
    static QString color11();
    static QString color12();
    static QString color13();
    static QString color14();
    static QString color15();

private:
    static QString readValue(const QString &section, const QString &key);
};

#endif // THEME_H
