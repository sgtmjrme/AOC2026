#!/usr/bin/env python3

mapping = {
        'r': {'r':6,'o':1,'y':2,'g':3,'b':4,'v':5},
        'o': {'r':5,'o':6,'y':1,'g':2,'b':3,'v':4},
        'y': {'r':4,'o':5,'y':6,'g':1,'b':2,'v':3},
        'g': {'r':3,'o':4,'y':5,'g':6,'b':1,'v':2},
        'b': {'r':2,'o':3,'y':4,'g':5,'b':6,'v':1},
        'v': {'r':1,'o':2,'y':3,'g':4,'b':5,'v':6}
    }

def main():
    SAMPLE = '<REMOVED>'
    #P1
    dist = 0
    SAMPLE='r' + SAMPLE
    for i in range(1,len(SAMPLE)):
        newdist = mapping[SAMPLE[i-1]][SAMPLE[i]]
        dist += newdist
    print(dist)

    #P2
    counteach = {}
    for c in SAMPLE:
        counteach[c] = counteach.get(c,0) + 1
    counteach['r'] -= 1 #Reset from the addition before
    dist = 0
    lastPlace = 'r'
    for i in ['r','v','b','g','y','o']:
        if not i in SAMPLE: continue #Only reset my last place if I actually had one
        dist += mapping[lastPlace][i]
        dist += (counteach[i] - 1) * 6 #Stupid off by 1 error
        lastPlace = i
    print(dist)

if __name__ == '__main__':
    main()
