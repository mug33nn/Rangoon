#include "ranpeas_common.h"

RANGOON_BOF_ENTRY {
    (void)args;
    (void)args_len;

    rb_section("Hardware");
    rb_preview_file("CPU", "/proc/cpuinfo", 40, 8191);
    rb_preview_file("Memory", "/proc/meminfo", 24, 4096);
    rb_preview_file("DMI Product", "/sys/devices/virtual/dmi/id/product_name", 4, 512);
    rb_preview_file("DMI Vendor", "/sys/devices/virtual/dmi/id/sys_vendor", 4, 512);
    rb_preview_file("DMI Version", "/sys/devices/virtual/dmi/id/product_version", 4, 512);
    rb_list_dir("USB Devices", "/sys/bus/usb/devices", 80, 0);
    rb_list_dir("PCI Devices", "/sys/bus/pci/devices", 80, 0);

    RANGOON_BOF_RETURN();
}
