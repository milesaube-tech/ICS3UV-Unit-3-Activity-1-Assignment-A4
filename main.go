/*
 * Author Miles Aube
 * Version 1.0.0
 * Date 2025-11-19
 * This is a program to find avergae of three numbers
 */

package main

import "fmt"

func main () {

// set Constants 
var Constant1 float64 = 56.9
var Constant2 float64 = 89.7
var Constant3 float64 = 90.2

// calculate average
var Average float64 = (Constant1 + Constant2 + Constant3) /3

//display result
fmt.Println(" The average of " , Constant1 , "," , Constant2 , "," , Constant3, " is " , Average)
}