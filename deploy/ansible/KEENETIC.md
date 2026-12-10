# How to setup IPV6 forwarding from VPS to your home router with Wireguard tunnel
1. Save wg0.conf from ansible-playbook output
2. Import to Keenetic in connections.wireguard
3. Run
    ```
    interface <YourInterfaceName> ipv6 address auto
    system configuration save
    ```
4. Setup connection priority
5. Set address to router
    ```
    interface Wireguard0 ipv6 prefix 2a0b:4140:6099:1::/64
    system configuration save
    ```
6. Enable dhcpv6 on router
    ```
    ipv6 subnet Default
    mode dhcp
    exit
    system configuration save
    ```
7. TODO.....
