# vailmidi2keyboard

## Short Description

Just a small terminal app that checks for a midi input and translates notes 1 and 2
to characters '[' and ']'.

I had better luck on vband using the square brackets than the left and right ctrl,
but I left the keycodes for them in the code and just sloppily left

```
//keyUp(LeftCtrl)
keyUp(LeftSquareBracket)
```

so anyone can easily just remove/comment in and out whichever they prefer.


## Important Notes

### 0
You might need to make macOS not block synthetic keyboard events. Long time since
I've done that myself, but it should be here:

```
System Settings
    Privacy & Security
        Accessibility
```

### 1
I do not have the Vail adapter myself and tested this using a M-AUDIO midi keyboard...  

### 2
I only tested this on macOS.

### 3
This was done with the help of AI.

### 4
I take no responsibility for anything :) but I really hope it proves itself useful.


## License

This project is licensed under the GNU General Public License v3.0 or later
(GPL-3.0-or-later). See the LICENSE file for details.


.  
.  

73,  
KF0YHX
