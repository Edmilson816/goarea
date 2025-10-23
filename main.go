package goarea

import "math"

const Pi = 3.1416

func Circ(raio float64) float64{ //Lembrando que quando o nome da função ou constante começa com letra miuscula ela se torna pública
	return math.Pow(raio, 2) * Pi
}

func Rect(base, altura float64) float64{
	return base * altura
}

func _TrianguloEq(base, altura float64) float64{ //Quando tem o anderline _  no inicio do nome da função significa que a função não está visível
	return (base * altura) / 2
}











