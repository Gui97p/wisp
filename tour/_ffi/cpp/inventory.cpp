#include <map>
#include <stdexcept>
#include <string>

class Inventory {
public:
    void add(const std::string &name, int quantity) {
        items[name] += quantity;
    }

    int remove(const std::string &name, int quantity) {
        auto found = items.find(name);
        if (found == items.end()) {
            throw std::out_of_range("no such item");
        }
        if (found->second < quantity) {
            throw std::invalid_argument("not enough items");
        }
        found->second -= quantity;
        return found->second;
    }

    int count(const std::string &name) const {
        auto found = items.find(name);
        return found == items.end() ? 0 : found->second;
    }

    int kinds() const {
        return (int)items.size();
    }

private:
    std::map<std::string, int> items;
};

extern "C" {

void *inv_new(void) {
    return new Inventory();
}

void inv_free(void *inv) {
    delete static_cast<Inventory *>(inv);
}

void inv_add(void *inv, const char *name, int quantity) {
    static_cast<Inventory *>(inv)->add(name, quantity);
}

int inv_count(const void *inv, const char *name) {
    return static_cast<const Inventory *>(inv)->count(name);
}

int inv_kinds(const void *inv) {
    return static_cast<const Inventory *>(inv)->kinds();
}

int inv_remove(void *inv, const char *name, int quantity) {
    try {
        return static_cast<Inventory *>(inv)->remove(name, quantity);
    } catch (const std::exception &) {
        return -1;
    }
}

}
