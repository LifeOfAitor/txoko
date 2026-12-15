# Still screenshot of the car scene for the README.
Output docs/images/scene-car.gif
Source docs/tapes/settings.tape
Set FontSize 14
Set Width 1000
Set Height 640
Set WindowBar ""

Hide
Type "export PATH=$PWD/bin:$PATH && clear" Enter
Type "txoko --seed 7 --scene car --season spring --growth 0.07" Enter
Show
Sleep 3s
Screenshot docs/images/scene-car.png
Sleep 1s
Type "q"
