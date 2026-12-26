def bulbs_on(bulbs):
    on = set()
    for b in bulbs:
        if b in on:
            on.remove(b)  # was ON, now OFF
        else:
            on.add(b)     # was OFF, now ON
    return sorted(on)